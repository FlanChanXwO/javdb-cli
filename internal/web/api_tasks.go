package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// taskDetail is the inspectable payload behind a finished task. It stays
// separate from the downloadable workbook so the Tasks page can show what was
// picked (for example which magnet won) without re-running the crawl.
type taskDetail struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	Note    string     `json:"note,omitempty"`
}

// Task is a long-running export job with live progress. Tasks run in the
// background so the browser does not block on a multi-minute magnet crawl.
type Task struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    string `json:"status"`   // queued | running | done | error | canceled
	Progress  int    `json:"progress"` // 0..100
	Current   int    `json:"current"`
	Total     int    `json:"total"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	HasTxt    bool   `json:"has_txt"`
	TxtName   string `json:"txt_name,omitempty"`
	HasDetail bool   `json:"has_detail"`

	Order uint64 `json:"-"` // monotonic creation order, stable for sorting
	key   string // request key used to make creation idempotent
	// account is the user id active when the task was created. Personal-library
	// exports read that account's data, so a switch must not let the task run
	// under the new credentials.
	account  int64
	fileName string
	content  []byte
	txtName  string
	txtData  []byte
	detail   *taskDetail
	cancel   context.CancelFunc
}

// taskMaxRetained caps how many finished tasks keep their workbook in memory.
// Without it a long-lived server would accumulate every export forever.
const taskMaxRetained = 80

type taskManager struct {
	mu    sync.RWMutex
	tasks map[string]*Task
	seq   uint64
}

func newTaskManager() *taskManager {
	return &taskManager{tasks: map[string]*Task{}}
}

func isTerminalStatus(status string) bool {
	return status == "done" || status == "error" || status == "canceled"
}

// snapshotLocked copies the client-visible fields. The caller must hold the
// manager lock: workers mutate the live task, so handing out the pointer would
// let a poll serialize half-written state (and race the writer).
func (t *Task) snapshotLocked() Task {
	return Task{
		ID: t.ID, Type: t.Type, Title: t.Title, Status: t.Status,
		Progress: t.Progress, Current: t.Current, Total: t.Total,
		Message: t.Message, Error: t.Error,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		HasTxt: t.HasTxt, TxtName: t.TxtName, HasDetail: t.HasDetail,
		Order: t.Order,
	}
}

// addOrGet registers t unless an identical queued/running task already exists,
// in which case it returns that task instead. Lookup and insertion happen under
// one write lock: two simultaneous retries of the same request would otherwise
// both miss the lookup and each start a crawl of the same thing.
func (m *taskManager) addOrGet(key string, t *Task) (Task, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if key != "" {
		for _, cur := range m.tasks {
			if cur.key == key && (cur.Status == "queued" || cur.Status == "running") {
				return cur.snapshotLocked(), true
			}
		}
	}
	m.seq++
	t.Order = m.seq
	t.ID = fmt.Sprintf("t%d-%d", time.Now().UnixMilli(), m.seq)
	now := time.Now().Format(time.RFC3339)
	t.CreatedAt, t.UpdatedAt = now, now
	m.tasks[t.ID] = t
	m.evictLocked()
	return t.snapshotLocked(), false
}

// evictLocked drops the oldest finished tasks once the retention cap is passed.
func (m *taskManager) evictLocked() {
	finished := 0
	for _, t := range m.tasks {
		if isTerminalStatus(t.Status) {
			finished++
		}
	}
	for finished > taskMaxRetained {
		var oldest *Task
		for _, t := range m.tasks {
			if !isTerminalStatus(t.Status) {
				continue
			}
			if oldest == nil || t.Order < oldest.Order {
				oldest = t
			}
		}
		if oldest == nil {
			return
		}
		delete(m.tasks, oldest.ID)
		finished--
	}
}

// findActive returns an identical queued/running task, if any. Read-only: task
// creation must use addOrGet, which does the lookup and the insert atomically.
func (m *taskManager) findActive(key string) (Task, bool) {
	if key == "" {
		return Task{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.tasks {
		if t.key == key && (t.Status == "queued" || t.Status == "running") {
			return t.snapshotLocked(), true
		}
	}
	return Task{}, false
}

func (m *taskManager) get(id string) (Task, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	if !ok {
		return Task{}, false
	}
	return t.snapshotLocked(), true
}

func (m *taskManager) list() []Task {
	m.mu.RLock()
	out := make([]Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t.snapshotLocked())
	}
	m.mu.RUnlock()
	// Go map iteration order is random; always sort by the monotonic creation
	// order so the Tasks page never reshuffles on each poll. Newest first.
	sort.Slice(out, func(i, j int) bool { return out[i].Order > out[j].Order })
	return out
}

func (m *taskManager) remove(id string) {
	m.mu.Lock()
	delete(m.tasks, id)
	m.mu.Unlock()
}

// cancelTask cancels a queued/running job and records the terminal state in the
// same critical section, so a worker cannot slip a "queued" update in between.
func (m *taskManager) cancelTask(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[id]
	if !ok || isTerminalStatus(t.Status) || (t.Status != "running" && t.Status != "queued") {
		return false
	}
	if t.cancel != nil {
		t.cancel()
	}
	t.Status = "canceled"
	t.Message = "已取消"
	t.UpdatedAt = time.Now().Format(time.RFC3339)
	m.evictLocked()
	return true
}

// update moves a task to a new state. A task that already reached a terminal
// state is frozen: a late worker must not resurrect a canceled task, and a
// cancel racing the final update must not be overwritten by "done".
func (m *taskManager) update(t *Task, status string, progress, current, total int, message string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if prev := t.Status; isTerminalStatus(prev) && status != prev {
		return false
	}
	wasTerminal := isTerminalStatus(t.Status)
	t.Status = status
	t.Progress = progress
	t.Current = current
	t.Total = total
	if message != "" {
		t.Message = message
	}
	t.UpdatedAt = time.Now().Format(time.RFC3339)
	// Retention has to run when a task finishes too, not only when a new one is
	// created: a batch that ends after the last creation would otherwise keep
	// every result past the cap until the next request arrives.
	if !wasTerminal && isTerminalStatus(status) {
		m.evictLocked()
	}
	return true
}

// failTask records an error and moves to the error state in one critical
// section, refusing if the task was already canceled/finished. This keeps a
// cancel that raced the failure from being overwritten by a late error.
func (m *taskManager) failTask(t *Task, msg, message string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if isTerminalStatus(t.Status) {
		return false
	}
	t.Error = msg
	t.Status = "error"
	t.Message = message
	t.UpdatedAt = time.Now().Format(time.RFC3339)
	m.evictLocked()
	return true
}

// finish stores the downloadable artifacts under the same lock that guards the
// snapshot, so a download can never observe a half-written result.
func (m *taskManager) finish(t *Task, fileName string, content []byte, txtName string, txtData []byte, d *taskDetail) {
	m.mu.Lock()
	t.fileName, t.content = fileName, content
	t.txtName, t.txtData = txtName, txtData
	t.detail = d
	t.HasTxt = len(txtData) > 0
	t.TxtName = txtName
	t.HasDetail = d != nil
	m.mu.Unlock()
}

func (m *taskManager) download(id string, wantTxt bool) ([]byte, string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	if !ok || t.Status != "done" {
		return nil, "", false
	}
	if wantTxt {
		if len(t.txtData) == 0 {
			return nil, "", false
		}
		return t.txtData, t.txtName, true
	}
	return t.content, t.fileName, true
}

func (m *taskManager) detailOf(id string) (Task, *taskDetail, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	if !ok {
		return Task{}, nil, false
	}
	return t.snapshotLocked(), t.detail, true
}

// ---------- HTTP handlers ----------

func (s *Server) handleTasksList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"tasks": nonNil(s.tasks.list())})
}

func (s *Server) handleTaskGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := s.tasks.get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleTaskCancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := s.tasks.get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if s.tasks.cancelTask(id) {
		s.logf("warn", "用户取消任务：%s", t.Title)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTaskDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	wantTxt := r.URL.Query().Get("fmt") == "txt"
	// ?fmt=txt serves the plain magnet list (one link per line) that some users
	// prefer for bulk offline download; the default stays the Excel workbook.
	data, name, ok := s.tasks.download(id, wantTxt)
	if !ok {
		msg := "result not ready"
		if wantTxt {
			msg = "txt result not available"
		}
		writeError(w, http.StatusNotFound, msg)
		return
	}
	if wantTxt {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		w.Header().Set("Content-Type", "application/vnd.ms-excel; charset=utf-8")
	}
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+urlPathEscape(name))
	w.Write(data)
}

func (s *Server) handleTaskDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := s.tasks.get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if t.Status == "running" || t.Status == "queued" {
		writeError(w, http.StatusConflict, "任务仍在执行，请先取消后再删除")
		return
	}
	s.tasks.remove(id)
	s.logf("info", "删除任务：%s", t.Title)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	t, detail, ok := s.tasks.detailOf(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":     t.ID,
		"title":  t.Title,
		"status": t.Status,
		"detail": detail,
	})
}

// Create a task. Body: {type:"list-magnets"|"list-all"|"export-all", params:{...}, title:"..."}
func (s *Server) handleTaskCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type   string            `json:"type"`
		Title  string            `json:"title"`
		Params map[string]string `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if req.Type == "" {
		req.Type = "list-magnets"
	}
	if req.Params == nil {
		req.Params = map[string]string{}
	}
	if req.Title == "" {
		req.Title = "导出任务"
	}

	// A retried POST (lost response, double click) must not start a second crawl
	// of the same thing: return the already queued/running task instead. The key
	// carries the active account because personal-library exports read that
	// account's data — two users exporting "the same" library must not share one.
	account := s.client.AccountUserID()
	key := taskRequestKey(req.Type, req.Params, account)
	ctx, cancel := context.WithCancel(context.Background())
	t := &Task{
		Type: req.Type, Title: req.Title, Status: "queued",
		Progress: 0, Message: "排队中…", cancel: cancel, key: key, account: account,
	}
	snapshot, existing := s.tasks.addOrGet(key, t)
	if existing {
		cancel()
		writeJSON(w, http.StatusOK, snapshot)
		return
	}
	s.logf("info", "创建任务 %s：%s", t.Type, t.Title)

	go func() {
		defer cancel()
		s.runTask(ctx, t, req.Params)
	}()

	writeJSON(w, http.StatusOK, snapshot)
}

// taskRequestKey builds a stable identity for "the same export request" so a
// client retry can be matched to the task it already created. The account id is
// part of the identity: exports can read per-user data, and a task created by
// one account must never be handed to another.
func taskRequestKey(taskType string, params map[string]string, account int64) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(taskType)
	b.WriteString("\x00@")
	b.WriteString(strconv.FormatInt(account, 10))
	for _, k := range keys {
		b.WriteString("\x00")
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(params[k])
	}
	return b.String()
}

func (s *Server) runTask(ctx context.Context, t *Task, p map[string]string) {
	// Serialize all batch tasks: only one export job hits JavDB at a time, at a
	// deliberately slow, human-like pace. This prevents anti-bot rate limits.
	s.tasks.update(t, "queued", 0, 0, 0, "排队中（同时只运行一个导出任务）…")
	s.batchMu.Lock()
	defer s.batchMu.Unlock()
	if ctx.Err() != nil {
		s.tasks.update(t, "canceled", 0, 0, 0, "已取消")
		s.logf("warn", "任务已取消（排队中）：%s", t.Title)
		return
	}
	// The task captured an account when it was created. If the user switched
	// meanwhile, running now would read a different user's library and mix two
	// accounts' data into one workbook.
	if t.account != 0 {
		if current := s.client.AccountUserID(); current != t.account {
			s.tasks.failTask(t, "账号已切换，任务未执行", "创建任务后切换了账号，请重新创建")
			s.logf("warn", "任务因账号切换而终止：%s", t.Title)
			return
		}
	}
	s.logf("info", "开始执行：%s", t.Title)
	switch t.Type {
	case "list-magnets":
		s.runListMagnetsTask(ctx, t, p)
	case "list-all":
		s.runListAllTask(ctx, t, p)
	case "export-all":
		s.runExportAllTask(ctx, t, p)
	default:
		s.tasks.failTask(t, "unknown task type: "+t.Type, "")
	}
}

func (s *Server) runListMagnetsTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 2, 0, 0, "正在收集清单影片…")
	// Collect all movies in the list first (reuse recursive collector).
	items, _, err := s.exportCollectAll(ctx, "list-movies", map[string]string{
		"id": p["id"], "kind": "list",
		"delay_min_ms": p["delay_min_ms"], "delay_max_ms": p["delay_max_ms"], "delay_ms": p["delay_ms"],
	})
	if err != nil {
		s.tasks.failTask(t, err.Error(), "收集失败")
		s.logf("error", "清单收集失败（%s）：%v", p["id"], err)
		return
	}
	if len(items) == 0 {
		s.tasks.failTask(t, "清单没有影片", "清单为空")
		s.logf("warn", "清单 %s 没有影片", p["id"])
		return
	}
	s.logf("info", "清单 %s 共 %d 部影片，开始抓取磁力", p["id"], len(items))

	s.tasks.update(t, "running", 5, 0, len(items), "开始抓取磁力…")
	delayMin, delayMax := resolveDelayRange(p)
	rows, stats := s.runMagnetsExport(ctx, items, delayMin, delayMax,
		func(done, total int) {
			if ctx.Err() != nil {
				return
			}
			pct := 5 + int(float64(done)/float64(total)*94)
			if pct > 99 {
				pct = 99
			}
			s.tasks.update(t, "running", pct, done, total, fmt.Sprintf("已处理 %d/%d 部", done, total))
			if done%10 == 0 || done == total {
				s.logf("info", "磁力进度 %d/%d", done, total)
			}
		})
	if ctx.Err() != nil {
		s.tasks.update(t, "canceled", t.Progress, t.Current, t.Total, "已取消")
		return
	}

	header := []string{"番号", "标题", "发行日期", "磁力数", "最大-名称", "最大-大小", "最大-链接",
		"中字数", "中字-名称", "中字-大小", "中字-链接", "LTX数", "LTX-名称", "LTX-大小", "LTX-链接", "状态"}
	rowsOut := [][]string{header}
	for _, r := range rows {
		rowsOut = append(rowsOut, []string{
			r.Number, r.Title, r.ReleaseDate, strconv.Itoa(r.MagnetCount),
			r.MaxTitle, r.MaxSize, r.MaxLink,
			strconv.Itoa(r.SubCount), r.SubTitle, r.SubSize, r.SubLink,
			strconv.Itoa(r.LtxCount), r.LtxTitle, r.LtxSize, r.LtxLink, r.Status,
		})
	}
	fileName := "javdb-清单磁力-" + safeTaskName(p["title"]) + ".xls"
	content := buildTaskWorkbook([]taskSheet{{Name: "磁力导出", Rows: rowsOut}})

	// A plain magnet list (one link per line, deduplicated) so the whole set can
	// be pasted into a netdisk offline-download box in one go.
	links := make([]string, 0, len(rows))
	seen := map[string]bool{}
	addLink := func(link string) {
		link = strings.TrimSpace(link)
		if link == "" || seen[link] {
			return
		}
		seen[link] = true
		links = append(links, link)
	}
	for _, r := range rows {
		addLink(r.MaxLink)
		addLink(r.SubLink)
		addLink(r.LtxLink)
	}
	var txtName string
	var txtData []byte
	if len(links) > 0 {
		txtData = []byte(strings.Join(links, "\n") + "\n")
		txtName = "javdb-清单磁力-" + safeTaskName(p["title"]) + ".txt"
	}

	// Detail view: what was actually picked per movie, for eyeballing a run
	// before downloading the workbook.
	detailRows := make([][]string, 0, len(rows))
	for _, r := range rows {
		detailRows = append(detailRows, []string{
			r.Number, r.Title, strconv.Itoa(r.MagnetCount), r.MaxSize, r.MaxLink, r.SubLink, r.LtxLink, r.Status,
		})
	}
	detail := &taskDetail{
		Columns: []string{"番号", "标题", "磁力数", "最大-大小", "最大-链接", "中字-链接", "LTX-链接", "状态"},
		Rows:    detailRows,
	}
	s.tasks.finish(t, fileName, content, txtName, txtData, detail)

	s.tasks.update(t, "done", 100, stats.Total, stats.Total,
		fmt.Sprintf("完成：%d/%d 成功 · 中字 %d · LTX %d", stats.Success, stats.Total, stats.WithSub, stats.WithLtx))
	s.logf("info", "任务完成：%s · 成功 %d/%d · 中字 %d · LTX %d", t.Title, stats.Success, stats.Total, stats.WithSub, stats.WithLtx)
}

func (s *Server) runListAllTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 5, 0, 0, "正在收集清单全部影片…")
	items, pages, err := s.exportCollectAll(ctx, "list-movies", map[string]string{
		"id": p["id"], "kind": "list",
		"delay_min_ms": p["delay_min_ms"], "delay_max_ms": p["delay_max_ms"], "delay_ms": p["delay_ms"],
	})
	if err != nil {
		s.tasks.failTask(t, err.Error(), "收集失败")
		return
	}
	rowsOut, err := taskRowsFromItems(items, true)
	if err != nil {
		s.tasks.failTask(t, err.Error(), "生成数据失败")
		return
	}
	s.tasks.finish(t, "javdb-清单全部-"+safeTaskName(p["title"])+".xls",
		buildTaskWorkbook(chunkTaskRows(rowsOut, 60000, "影片")), "", nil,
		itemDetailPreview(items))
	s.tasks.update(t, "done", 100, len(items), len(items), fmt.Sprintf("完成：%d 部影片（%d 页）", len(items), pages))
	s.logf("info", "任务完成：%s · %d 部影片（%d 页）", t.Title, len(items), pages)
}

func (s *Server) runExportAllTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 5, 0, 0, "正在递归收集全部结果…")
	items, pages, err := s.exportCollectAll(ctx, p["source"], p)
	if err != nil {
		s.tasks.failTask(t, err.Error(), "收集失败")
		s.logf("error", "递归收集失败（%s）：%v", p["source"], err)
		return
	}
	rowsOut, err := taskRowsFromItems(items, p["is_movie"] != "false")
	if err != nil {
		s.tasks.failTask(t, err.Error(), "生成数据失败")
		s.logf("error", "生成数据失败：%v", err)
		return
	}
	s.tasks.finish(t, "javdb-全部-"+safeTaskName(p["title"])+".xls",
		buildTaskWorkbook(chunkTaskRows(rowsOut, 60000, "数据")), "", nil,
		itemDetailPreview(items))
	s.tasks.update(t, "done", 100, len(items), len(items), fmt.Sprintf("完成：%d 条（%d 页）", len(items), pages))
	s.logf("info", "任务完成：%s · %d 条（%d 页）", t.Title, len(items), pages)
}

// ---------- Workbook helpers (server-side, for downloadable task results) ----------

type taskSheet struct {
	Name string
	Rows [][]string
}

func taskRowsFromItems(items []map[string]any, isMovie bool) ([][]string, error) {
	var cols []struct {
		name string
		get  func(map[string]any) string
	}
	if isMovie {
		cols = []struct {
			name string
			get  func(map[string]any) string
		}{
			{"番号", func(m map[string]any) string { return exportToStr(m["number"]) }},
			{"标题", func(m map[string]any) string { return exportToStr(m["title"]) }},
			{"ID", func(m map[string]any) string { return exportToStr(m["id"]) }},
			{"发行日期", func(m map[string]any) string { return strings.TrimSpace(exportToStr(m["release_date"])) }},
			{"时长", func(m map[string]any) string {
				if v, ok := m["duration"]; ok {
					return exportToStr(v)
				}
				return ""
			}},
			{"评分", func(m map[string]any) string {
				if v, ok := m["score"]; ok {
					return exportToStr(v)
				}
				return ""
			}},
			{"磁力数", func(m map[string]any) string {
				if v, ok := m["magnets_count"]; ok {
					return exportToStr(v)
				}
				return ""
			}},
			{"封面", func(m map[string]any) string { return exportToStr(m["cover_url"]) }},
		}
	} else {
		cols = []struct {
			name string
			get  func(map[string]any) string
		}{
			{"名称", func(m map[string]any) string {
				for _, k := range []string{"name", "title", "name_zht", "number"} {
					if v := exportToStr(m[k]); v != "" {
						return v
					}
				}
				return ""
			}},
			{"ID", func(m map[string]any) string { return exportToStr(m["id"]) }},
			{"番号", func(m map[string]any) string { return exportToStr(m["number"]) }},
			{"影片数", func(m map[string]any) string {
				for _, k := range []string{"movies_count", "videos_count"} {
					if v := exportToStr(m[k]); v != "" {
						return v
					}
				}
				return ""
			}},
		}
	}
	rows := make([][]string, 0, len(items)+1)
	header := make([]string, len(cols))
	for i, c := range cols {
		header[i] = c.name
	}
	rows = append(rows, header)
	for _, it := range items {
		row := make([]string, len(cols))
		for i, c := range cols {
			row[i] = c.get(it)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func chunkTaskRows(rows [][]string, size int, prefix string) []taskSheet {
	if len(rows) <= size+1 {
		return []taskSheet{{Name: prefix, Rows: rows}}
	}
	header := rows[0]
	body := rows[1:]
	var sheets []taskSheet
	for i := 0; i < len(body); i += size {
		end := i + size
		if end > len(body) {
			end = len(body)
		}
		sheetRows := make([][]string, 0, end-i+1)
		sheetRows = append(sheetRows, header)
		sheetRows = append(sheetRows, body[i:end]...)
		sheets = append(sheets, taskSheet{Name: fmt.Sprintf("%s%d", prefix, len(sheets)+1), Rows: sheetRows})
	}
	return sheets
}

func buildTaskWorkbook(sheets []taskSheet) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<?mso-application progid=\"Excel.Sheet\"?>\n")
	b.WriteString("<Workbook xmlns=\"urn:schemas-microsoft-com:office:spreadsheet\" xmlns:ss=\"urn:schemas-microsoft-com:office:spreadsheet\">\n")
	for _, sh := range sheets {
		b.WriteString("<Worksheet ss:Name=\"" + xmlEscape(sh.Name) + "\"><Table>\n")
		for _, row := range sh.Rows {
			b.WriteString("<Row>")
			for _, cell := range row {
				b.WriteString("<Cell><Data ss:Type=\"String\">" + xmlEscape(cell) + "</Data></Cell>")
			}
			b.WriteString("</Row>\n")
		}
		b.WriteString("</Table></Worksheet>\n")
	}
	b.WriteString("</Workbook>")
	return []byte("\ufeff" + b.String())
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;")
	return r.Replace(s)
}

func safeTaskName(s string) string {
	return strings.NewReplacer("\\", "_", "/", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_", " ", "_").Replace(s)
}

// taskDetailMaxRows caps the inspectable preview so a huge export cannot bloat
// the in-memory task list.
const taskDetailMaxRows = 300

// itemDetailPreview turns collected items into a bounded table for the task
// detail panel. It is a preview, not a second copy of the export.
func itemDetailPreview(items []map[string]any) *taskDetail {
	rows := make([][]string, 0, len(items))
	for i, it := range items {
		if i >= taskDetailMaxRows {
			break
		}
		rows = append(rows, []string{
			exportToStr(it["id"]),
			exportToStr(it["title"]),
			exportToStr(it["number"]),
			exportToStr(it["release_date"]),
		})
	}
	d := &taskDetail{
		Columns: []string{"ID", "名称", "番号", "发行日期"},
		Rows:    rows,
	}
	if len(items) > len(rows) {
		d.Note = fmt.Sprintf("共 %d 条，仅显示前 %d 条；完整数据请下载 Excel", len(items), len(rows))
	} else {
		d.Note = fmt.Sprintf("共 %d 条", len(items))
	}
	return d
}

// urlPathEscape performs minimal RFC3986 escaping for the Content-Disposition filename.
func urlPathEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
