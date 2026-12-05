package web

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
)

// exportPageSize is the page size used when collecting every page of a result
// set for export. It is intentionally larger than the UI page size to reduce
// the number of round trips to the upstream API.
const exportPageSize = 100

// exportMaxPages is a hard safety cap so a broken upstream response cannot make
// the recursive collector loop forever.
const exportMaxPages = 500

// ---------- Magnet classification rules ----------
// Ported from the user's javbus_monthly_magnets.py reference script:
//   - largest magnet: max numeric size, chosen locally (never trust sortBy)
//   - Chinese subtitle magnet: cnsub flag, keyword in title, or code suffix
//   - LTX magnet: standalone "LTX" token in the title

var exportSubKeywords = []string{
	"中文字幕", "中字", "蓝光中字", "中字无修", "中字高清",
	"简中", "繁中", "简体", "繁体", "中文", "字幕", "chinese-sub", "chs", "cht",
}

// RE2 has no lookahead, so the trailing boundary is consumed instead of asserted.
var exportSubSuffixRe = regexp.MustCompile(`(?i)^[-_\s]?(?:ch|uc|cn|c)(?:[-_.\s)\]】（(（]|$)`)
var exportCodeRe = regexp.MustCompile(`(?i)([a-z]+)[-_]?(\d+)`)

func exportToStr(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	case bool:
		return strconv.FormatBool(t)
	}
	return ""
}

func exportToBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t == "true" || t == "1"
	}
	return false
}

func exportMagnetSize(m map[string]any) int64 {
	switch t := m["size"].(type) {
	case float64:
		return int64(t)
	case int:
		return int64(t)
	case int64:
		return t
	case json.Number:
		n, _ := t.Int64()
		return n
	case string:
		n, _ := strconv.ParseInt(t, 10, 64)
		return n
	}
	return 0
}

func exportFormatSizeMB(n int64) string {
	if n <= 0 {
		return "-"
	}
	if n >= 1024 {
		return fmt.Sprintf("%.2f GB", float64(n)/float64(1024))
	}
	return fmt.Sprintf("%d MB", n)
}

func exportNormalizeCode(mid string) string {
	m := exportCodeRe.FindStringSubmatch(strings.ReplaceAll(mid, "_", "-"))
	if m == nil {
		return strings.ToLower(mid)
	}
	return strings.ToLower(m[1]) + "-" + m[2]
}

func exportIsChineseSubtitle(name, number string, cnsub bool) bool {
	if cnsub {
		return true
	}
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" {
		return false
	}
	for _, k := range exportSubKeywords {
		if strings.Contains(low, k) {
			return true
		}
	}
	// Suffix form: DANDYA-053-C / JUQ-434-UC / ABC-123_CH
	flat := strings.NewReplacer("_", "-", " ", "-").Replace(low)
	base := exportNormalizeCode(number)
	if base != "" {
		if idx := strings.Index(flat, base); idx >= 0 {
			tail := flat[idx+len(base):]
			if exportSubSuffixRe.MatchString(tail) {
				return true
			}
		}
	}
	return false
}

func exportIsASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// exportIsLtx reports whether name contains "LTX" as a standalone token,
// matching the reference script's (?<![A-Za-z])LTX(?![A-Za-z]) rule.
func exportIsLtx(name string) bool {
	low := strings.ToLower(name)
	for i := 0; i+3 <= len(low); {
		j := strings.Index(low[i:], "ltx")
		if j < 0 {
			return false
		}
		abs := i + j
		beforeOK := abs == 0 || !exportIsASCIILetter(low[abs-1])
		afterOK := abs+3 == len(low) || !exportIsASCIILetter(low[abs+3])
		if beforeOK && afterOK {
			return true
		}
		i = abs + 3
	}
	return false
}

// exportPickLargest returns the largest magnet by size among items satisfying
// pred, together with the number of matching magnets.
func exportPickLargest(items []map[string]any, pred func(map[string]any) bool) (map[string]any, int) {
	var best map[string]any
	var bestSize int64 = -1
	count := 0
	for _, m := range items {
		if pred != nil && !pred(m) {
			continue
		}
		count++
		sz := exportMagnetSize(m)
		if best == nil || sz > bestSize {
			best = m
			bestSize = sz
		}
	}
	return best, count
}

// ---------- Recursive collection ----------

// handleExportAll collects every page of a result set and returns the merged,
// de-duplicated items in one response so the browser can export a single Excel.
func (s *Server) handleExportAll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Source string            `json:"source"`
		Params map[string]string `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if req.Source == "" {
		writeError(w, http.StatusBadRequest, "source is required")
		return
	}
	if req.Params == nil {
		req.Params = map[string]string{}
	}
	// Take the same batch lock as background tasks: a synchronous export must
	// never run concurrently with a queued job or another direct export.
	s.batchMu.Lock()
	defer s.batchMu.Unlock()
	items, pages, err := s.exportCollectAll(r.Context(), req.Source, req.Params)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": nonNil(items),
		"total": len(items),
		"pages": pages,
	})
}

func (s *Server) exportCollectPage(ctx context.Context, source string, p map[string]string, page, limit int) ([]map[string]any, error) {
	switch source {
	case "search":
		opt := javdb.SearchOptions{
			Page: page, Limit: limit, Zone: p["zone"], Sort: p["sort"],
			FilterBy: p["filter_by"], Type: p["type"],
		}
		res, err := s.client.Search(ctx, p["q"], opt)
		if err != nil {
			return nil, err
		}
		if opt.Type == "" || opt.Type == "movie" {
			return res.Movies(), nil
		}
		return res.Named(searchTypeKey(opt.Type)), nil
	case "browse":
		opt := javdb.BrowseOptions{
			Page: page, Limit: limit, Zone: p["zone"], Year: p["year"],
			Month: p["month"], Sort: p["sort"], Order: p["order"],
		}
		if v := p["tag"]; v != "" {
			opt.TagIDs = strings.Split(v, ",")
		}
		res, err := s.client.Browse(ctx, opt)
		if err != nil {
			return nil, err
		}
		return res.Movies(), nil
	case "list-movies", "entity":
		kind := p["kind"]
		if kind == "" {
			kind = "list"
		}
		res, err := s.client.EntityMovies(ctx, kind, p["id"], javdb.EntityMoviesOptions{
			Zone: p["zone"], Page: page, Limit: limit, Sort: p["sort"], Order: p["order"],
		})
		if err != nil {
			return nil, err
		}
		return res.Movies(), nil
	case "related-lists":
		res, err := s.client.RelatedLists(ctx, p["id"], page, limit)
		if err != nil {
			return nil, err
		}
		return res.Named("lists"), nil
	case "my-lists":
		res, err := s.client.MyLists(ctx, page, limit, p["sort_by"])
		if err != nil {
			return nil, err
		}
		return res.Named("lists"), nil
	case "top250":
		from, _ := strconv.Atoi(p["from"])
		res, err := s.client.Top250(ctx, p["zone"], p["year"], from, page, limit, p["ignore_watched"] == "true")
		if err != nil {
			return nil, err
		}
		return res.Named("movies"), nil
	case "rankings":
		switch p["kind"] {
		case "actors":
			res, err := s.client.RankingsActors(ctx, p["period"])
			if err != nil {
				return nil, err
			}
			return res.Named("actors"), nil
		case "playback":
			res, err := s.client.RankingsPlayback(ctx, p["filter_by"], p["period"])
			if err != nil {
				return nil, err
			}
			return res.Named("movies"), nil
		default:
			res, err := s.client.RankingsMovies(ctx, p["type"], p["period"])
			if err != nil {
				return nil, err
			}
			return res.Named("movies"), nil
		}
	case "user":
		var items []map[string]any
		var err error
		switch p["kind"] {
		case "watched":
			items, err = s.client.WatchedMovies(ctx)
		case "want":
			items, err = s.client.WantMovies(ctx)
		case "recent":
			items, err = s.client.RecentViewed(ctx)
		default:
			items, err = s.client.Collected(ctx, p["kind"])
		}
		return items, err
	default:
		return nil, fmt.Errorf("unknown export source: %s", source)
	}
}

func (s *Server) exportCollectAll(ctx context.Context, source string, p map[string]string) ([]map[string]any, int, error) {
	all := make([]map[string]any, 0)
	seen := map[string]bool{}
	pages := 0
	// Caller may tune the delay window, but waitOrDone clamps both bounds up to
	// minRequestInterval so the safe floor can never be bypassed.
	delayMin, delayMax := resolveDelayRange(p)
	// The upstream caps every page at 50 items regardless of the requested
	// limit, so we cannot stop based on len(items) < exportPageSize. Instead we
	// keep paging until a page yields no new (unseen) items, with a hard cap.
	stalePages := 0
	for page := 1; page <= exportMaxPages; page++ {
		// Pace page requests like a human flipping through pages.
		if page > 1 {
			if err := waitOrDone(ctx, delayMin, delayMax); err != nil {
				return nil, pages, err
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, pages, err
		}
		items, err := s.exportCollectPage(ctx, source, p, page, exportPageSize)
		if err != nil {
			// Never hand back a partial set as if it were complete: the caller
			// turns an error into a failed task, so the user is not misled.
			if len(all) > 0 {
				return nil, pages, fmt.Errorf("第 %d 页获取失败（已收集 %d 条）: %w", page, len(all), err)
			}
			return nil, pages, err
		}
		pages++
		if len(items) == 0 {
			return all, pages, nil
		}
		newCount := 0
		for _, it := range items {
			id := exportToStr(it["id"])
			if id != "" {
				if seen[id] {
					continue
				}
				seen[id] = true
			}
			all = append(all, it)
			newCount++
		}
		// These sources return their complete data in a single response.
		if source == "user" || source == "rankings" {
			return all, pages, nil
		}
		// A page with no new items means we have reached the end (or upstream
		// started repeating the last page). Two consecutive such pages is safe.
		if newCount == 0 {
			stalePages++
			if stalePages >= 2 {
				return all, pages, nil
			}
		} else {
			stalePages = 0
		}
	}
	// Hitting the page cap means the collection is provably incomplete.
	return nil, pages, fmt.Errorf("已达到页数上限 %d，导出可能不完整，请缩小范围后重试", exportMaxPages)
}

// ---------- Magnet export ----------

// magnetExportRow is one movie's magnet decision, ready for the Excel export.
type magnetExportRow struct {
	Number      string `json:"number"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"`
	MagnetCount int    `json:"magnet_count"`
	MaxTitle    string `json:"max_title"`
	MaxSize     string `json:"max_size"`
	MaxLink     string `json:"max_link"`
	SubCount    int    `json:"sub_count"`
	SubTitle    string `json:"sub_title"`
	SubSize     string `json:"sub_size"`
	SubLink     string `json:"sub_link"`
	LtxCount    int    `json:"ltx_count"`
	LtxTitle    string `json:"ltx_title"`
	LtxSize     string `json:"ltx_size"`
	LtxLink     string `json:"ltx_link"`
	Status      string `json:"status"`
}

// minRequestInterval is the hard floor for gaps between upstream requests in
// batch exports. It is intentionally conservative to look like a normal human
// browsing session and avoid triggering anti-scraping protections. Front-end
// values are clamped up to this value and never down.
const minRequestInterval = 4 * time.Second

// maxRequestInterval bounds user input. Without it a huge millisecond value
// could overflow duration arithmetic (and stall a task for years).
const maxRequestInterval = 10 * time.Minute

// parseDelayMs reads a millisecond delay from task params. Missing, malformed
// or non-positive values collapse to zero so the caller can apply defaults.
func parseDelayMs(raw string) time.Duration {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return 0
	}
	return time.Duration(v) * time.Millisecond
}

// resolveDelayRange turns the user-supplied window into a safe [min,max] pair.
// delay_ms stays supported as a fallback for older clients that only send one
// value. Both bounds are clamped into [minRequestInterval, maxRequestInterval],
// and a max below the min collapses to min, so no caller can talk the server
// into going faster than the floor (or slower than a sane ceiling).
func resolveDelayRange(p map[string]string) (time.Duration, time.Duration) {
	minDelay := parseDelayMs(p["delay_min_ms"])
	if minDelay == 0 {
		minDelay = parseDelayMs(p["delay_ms"])
	}
	maxDelay := parseDelayMs(p["delay_max_ms"])
	if minDelay < minRequestInterval {
		minDelay = minRequestInterval
	}
	if maxDelay < minDelay {
		maxDelay = minDelay
	}
	if minDelay > maxRequestInterval {
		minDelay = maxRequestInterval
	}
	if maxDelay > maxRequestInterval {
		maxDelay = maxRequestInterval
	}
	if maxDelay < minDelay {
		maxDelay = minDelay
	}
	return minDelay, maxDelay
}

// randomDelay picks a uniformly random gap inside [minD,maxD], with the lower
// bound always raised to the pacing floor. Kept separate from the sleep so the
// distribution can be tested without real waiting.
func randomDelay(minD, maxD time.Duration) time.Duration {
	if minD < minRequestInterval {
		minD = minRequestInterval
	}
	if maxD < minD {
		maxD = minD
	}
	if spread := maxD - minD; spread > 0 {
		return minD + time.Duration(rand.Int63n(int64(spread)+1))
	}
	return minD
}

// waitOrDone sleeps a random gap inside the window and returns early if ctx is
// canceled. The returned error lets the collector stop immediately instead of
// firing one more upstream request after a cancel.
func waitOrDone(ctx context.Context, minD, maxD time.Duration) error {
	select {
	case <-time.After(randomDelay(minD, maxD)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// MagnetExportStats summarizes a magnet export run.
type MagnetExportStats struct {
	Total   int `json:"total"`
	Success int `json:"success"`
	WithSub int `json:"with_sub"`
	WithLtx int `json:"with_ltx"`
}

// runMagnetsExport fetches magnets for each movie and applies the classification
// rules. progress(done, total) is called after each movie so async tasks can
// report a live progress bar.
func (s *Server) runMagnetsExport(ctx context.Context, movies []map[string]any, delayMin, delayMax time.Duration, progress func(done, total int)) ([]magnetExportRow, MagnetExportStats) {
	rows := make([]magnetExportRow, 0, len(movies))
	total := len(movies)
	for idx, movie := range movies {
		if ctx.Err() != nil {
			return rows, MagnetExportStats{Total: len(rows)}
		}
		id := exportToStr(movie["id"])
		row := magnetExportRow{
			Number:      exportToStr(movie["number"]),
			Title:       exportToStr(movie["title"]),
			ReleaseDate: exportToStr(movie["release_date"]),
			Status:      "ok",
		}
		if id == "" {
			row.Status = "skip: no id"
			rows = append(rows, row)
			if progress != nil {
				progress(idx+1, total)
			}
			continue
		}

		// Pace before every upstream magnet request, including the first one and
		// every retry. The list pages already consumed the window, so this keeps
		// the gap between the last page and the first magnet request honest.
		if err := waitOrDone(ctx, delayMin, delayMax); err != nil {
			return rows, MagnetExportStats{Total: len(rows)}
		}

		var magnets []map[string]any
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				// A retry is still an upstream request: it must observe the floor.
				if waitErr := waitOrDone(ctx, delayMin, delayMax); waitErr != nil {
					return rows, MagnetExportStats{Total: len(rows)}
				}
			}
			magnets, err = s.client.MovieMagnets(ctx, id)
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return rows, MagnetExportStats{Total: len(rows)}
			}
		}
		if err != nil {
			row.Status = "error: " + err.Error()
			rows = append(rows, row)
			if progress != nil {
				progress(idx+1, total)
			}
			continue
		}

		row.MagnetCount = len(magnets)
		number := row.Number
		if best, _ := exportPickLargest(magnets, nil); best != nil {
			row.MaxTitle = exportToStr(best["name"])
			row.MaxSize = exportFormatSizeMB(exportMagnetSize(best))
			row.MaxLink = javdb.MagnetURI(best)
		}
		if sub, cnt := exportPickLargest(magnets, func(m map[string]any) bool {
			return exportIsChineseSubtitle(exportToStr(m["name"]), number, exportToBool(m["cnsub"]))
		}); sub != nil {
			row.SubCount = cnt
			row.SubTitle = exportToStr(sub["name"])
			row.SubSize = exportFormatSizeMB(exportMagnetSize(sub))
			row.SubLink = javdb.MagnetURI(sub)
		}
		if ltx, cnt := exportPickLargest(magnets, func(m map[string]any) bool {
			return exportIsLtx(exportToStr(m["name"]))
		}); ltx != nil {
			row.LtxCount = cnt
			row.LtxTitle = exportToStr(ltx["name"])
			row.LtxSize = exportFormatSizeMB(exportMagnetSize(ltx))
			row.LtxLink = javdb.MagnetURI(ltx)
		}
		rows = append(rows, row)
		if progress != nil {
			progress(idx+1, total)
		}
	}

	stats := MagnetExportStats{Total: len(rows)}
	for _, row := range rows {
		if row.SubCount > 0 {
			stats.WithSub++
		}
		if row.LtxCount > 0 {
			stats.WithLtx++
		}
		if row.Status == "ok" {
			stats.Success++
		}
	}
	return rows, stats
}

// handleMagnetsExport fetches magnets for each supplied movie and applies the
// classification rules (largest / Chinese subtitle / LTX).
func (s *Server) handleMagnetsExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Movies  []map[string]any `json:"movies"`
		DelayMs int              `json:"delay_ms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if len(req.Movies) == 0 {
		writeError(w, http.StatusBadRequest, "movies is required")
		return
	}
	delayMin, delayMax := resolveDelayRange(map[string]string{
		"delay_min_ms": strconv.Itoa(req.DelayMs),
		"delay_max_ms": strconv.Itoa(req.DelayMs),
	})
	// Serialize with background tasks so the safe pacing is never doubled up by
	// two concurrent crawls.
	s.batchMu.Lock()
	defer s.batchMu.Unlock()
	rows, stats := s.runMagnetsExport(r.Context(), req.Movies, delayMin, delayMax, nil)
	writeJSON(w, http.StatusOK, map[string]any{
		"rows":     rows,
		"total":    stats.Total,
		"with_sub": stats.WithSub,
		"with_ltx": stats.WithLtx,
		"success":  stats.Success,
	})
}
