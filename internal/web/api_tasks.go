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

// Task is a long-running export job with live progress. Tasks run in the
// background so the browser does not block on a multi-minute magnet crawl.
type Task struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    string `json:"status"` // queued | running | done | error | canceled
	Progress  int    `json:"progress"` // 0..100
	Current   int    `json:"current"`
	Total     int    `json:"total"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`

	Order    uint64 `json:"-"` // monotonic creation order, stable for sorting
	fileName string
	content  []byte
	cancel   context.CancelFunc
}

type taskManager struct {
	mu    sync.RWMutex
	tasks map[string]*Task
	seq   uint64
}

func newTaskManager() *taskManager {
	return &taskManager{tasks: map[string]*Task{}}
}

func (m *taskManager) add(t *Task) {
	m.mu.Lock()
	m.seq++
	t.Order = m.seq
	t.ID = fmt.Sprintf("t%d-%d", time.Now().UnixMilli(), m.seq)
	now := time.Now().Format(time.RFC3339)
	t.CreatedAt, t.UpdatedAt = now, now
	m.tasks[t.ID] = t
	m.mu.Unlock()
}

func (m *taskManager) get(id string) (*Task, bool) {
	m.mu.RLock()
	t, ok := m.tasks[id]
	m.mu.RUnlock()
	return t, ok
}

func (m *taskManager) list() []*Task {
	m.mu.RLock()
	out := make([]*Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t)
	}
	m.mu.RUnlock()
	// Go map iteration order is random; always sort by the monotonic creation
	// order so the Tasks page never reshuffles on each poll. Newest first.
	sort.Slice(out, func(i, j int) bool { return out[i].Order > out[j].Order })
	return out
}

func (m *taskManager) update(t *Task, status string, progress, current, total int, message string) {
	m.mu.Lock()
	t.Status = status
	t.Progress = progress
	t.Current = current
	t.Total = total
	if message != "" {
		t.Message = message
	}
	t.UpdatedAt = time.Now().Format(time.RFC3339)
	m.mu.Unlock()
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
	if t.cancel != nil && (t.Status == "running" || t.Status == "queued") {
		t.cancel()
		s.tasks.update(t, "canceled", t.Progress, t.Current, t.Total, "已取消")
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTaskDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := s.tasks.get(id)
	if !ok || t.Status != "done" {
		writeError(w, http.StatusNotFound, "result not ready")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.ms-excel; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+urlPathEscape(t.fileName))
	w.Write(t.content)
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

	ctx, cancel := context.WithCancel(context.Background())
	t := &Task{
		Type: req.Type, Title: req.Title, Status: "queued",
		Progress: 0, Message: "排队中…", cancel: cancel,
	}
	s.tasks.add(t)

	go func() {
		defer cancel()
		s.runTask(ctx, t, req.Params)
	}()

	writeJSON(w, http.StatusOK, t)
}

func (s *Server) runTask(ctx context.Context, t *Task, p map[string]string) {
	// Serialize all batch tasks: only one export job hits JavDB at a time, at a
	// deliberately slow, human-like pace. This prevents anti-bot rate limits.
	s.tasks.update(t, "queued", 0, 0, 0, "排队中（同时只运行一个导出任务）…")
	s.batchMu.Lock()
	defer s.batchMu.Unlock()
	if ctx.Err() != nil {
		s.tasks.update(t, "canceled", 0, 0, 0, "已取消")
		return
	}
	switch t.Type {
	case "list-magnets":
		s.runListMagnetsTask(ctx, t, p)
	case "list-all":
		s.runListAllTask(ctx, t, p)
	case "export-all":
		s.runExportAllTask(ctx, t, p)
	default:
		s.tasks.update(t, "error", 0, 0, 0, "")
		t.Error = "unknown task type: " + t.Type
	}
}

func (s *Server) runListMagnetsTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 2, 0, 0, "正在收集清单影片…")
	// Collect all movies in the list first (reuse recursive collector).
	items, _, err := s.exportCollectAll(ctx, "list-movies", map[string]string{
		"id": p["id"], "kind": "list", "delay_ms": p["delay_ms"],
	})
	if err != nil {
		t.Error = err.Error()
		s.tasks.update(t, "error", 0, 0, 0, "收集失败")
		return
	}
	if len(items) == 0 {
		t.Error = "清单没有影片"
		s.tasks.update(t, "error", 0, 0, 0, "清单为空")
		return
	}

	s.tasks.update(t, "running", 5, 0, len(items), "开始抓取磁力…")
	delayMs, _ := strconv.Atoi(p["delay_ms"])
	if delayMs <= 0 {
		delayMs = 5000
	}
	rows, stats := s.runMagnetsExport(ctx, items, time.Duration(delayMs)*time.Millisecond,
		func(done, total int) {
			if ctx.Err() != nil { return }
			pct := 5 + int(float64(done)/float64(total)*94)
			if pct > 99 { pct = 99 }
			s.tasks.update(t, "running", pct, done, total, fmt.Sprintf("已处理 %d/%d 部", done, total))
		})
	if ctx.Err() != nil {
		s.tasks.update(t, "canceled", t.Progress, t.Current, t.Total, "已取消")
		return
	}

	header := []string{"番号","标题","发行日期","磁力数","最大-名称","最大-大小","最大-链接",
		"中字数","中字-名称","中字-大小","中字-链接","LTX数","LTX-名称","LTX-大小","LTX-链接","状态"}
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
	t.fileName = fileName
	t.content = buildTaskWorkbook([]taskSheet{{Name: "磁力导出", Rows: rowsOut}})
	s.tasks.update(t, "done", 100, stats.Total, stats.Total,
		fmt.Sprintf("完成：%d/%d 成功 · 中字 %d · LTX %d", stats.Success, stats.Total, stats.WithSub, stats.WithLtx))
}

func (s *Server) runListAllTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 5, 0, 0, "正在收集清单全部影片…")
	items, pages, err := s.exportCollectAll(ctx, "list-movies", map[string]string{"id": p["id"], "kind": "list", "delay_ms": p["delay_ms"]})
	if err != nil {
		t.Error = err.Error()
		s.tasks.update(t, "error", 0, 0, 0, "收集失败")
		return
	}
	rowsOut, err := taskRowsFromItems(items, true)
	if err != nil {
		t.Error = err.Error()
		s.tasks.update(t, "error", 0, 0, 0, "生成数据失败")
		return
	}
	t.fileName = "javdb-清单全部-" + safeTaskName(p["title"]) + ".xls"
	t.content = buildTaskWorkbook(chunkTaskRows(rowsOut, 60000, "影片"))
	s.tasks.update(t, "done", 100, len(items), len(items), fmt.Sprintf("完成：%d 部影片（%d 页）", len(items), pages))
}

func (s *Server) runExportAllTask(ctx context.Context, t *Task, p map[string]string) {
	s.tasks.update(t, "running", 5, 0, 0, "正在递归收集全部结果…")
	items, pages, err := s.exportCollectAll(ctx, p["source"], p)
	if err != nil {
		t.Error = err.Error()
		s.tasks.update(t, "error", 0, 0, 0, "收集失败")
		return
	}
	rowsOut, err := taskRowsFromItems(items, p["is_movie"] != "false")
	if err != nil {
		t.Error = err.Error()
		s.tasks.update(t, "error", 0, 0, 0, "生成数据失败")
		return
	}
	t.fileName = "javdb-全部-" + safeTaskName(p["title"]) + ".xls"
	t.content = buildTaskWorkbook(chunkTaskRows(rowsOut, 60000, "数据"))
	s.tasks.update(t, "done", 100, len(items), len(items), fmt.Sprintf("完成：%d 条（%d 页）", len(items), pages))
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
				if v, ok := m["duration"]; ok { return exportToStr(v) }
				return ""
			}},
			{"评分", func(m map[string]any) string {
				if v, ok := m["score"]; ok { return exportToStr(v) }
				return ""
			}},
			{"磁力数", func(m map[string]any) string {
				if v, ok := m["magnets_count"]; ok { return exportToStr(v) }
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
					if v := exportToStr(m[k]); v != "" { return v }
				}
				return ""
			}},
			{"ID", func(m map[string]any) string { return exportToStr(m["id"]) }},
			{"番号", func(m map[string]any) string { return exportToStr(m["number"]) }},
			{"影片数", func(m map[string]any) string {
				for _, k := range []string{"movies_count", "videos_count"} {
					if v := exportToStr(m[k]); v != "" { return v }
				}
				return ""
			}},
		}
	}
	rows := make([][]string, 0, len(items)+1)
	header := make([]string, len(cols))
	for i, c := range cols { header[i] = c.name }
	rows = append(rows, header)
	for _, it := range items {
		row := make([]string, len(cols))
		for i, c := range cols { row[i] = c.get(it) }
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
		if end > len(body) { end = len(body) }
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
