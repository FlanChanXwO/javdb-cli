package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// logEntry is one line in the live log view.
type logEntry struct {
	Seq   uint64 `json:"seq"`
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

// logBuffer keeps a bounded ring of recent events and fans new ones out to
// every connected browser. It never blocks a request: slow subscribers simply
// drop lines instead of stalling the handler that produced them.
type logBuffer struct {
	mu     sync.Mutex
	seq    uint64
	lines  []logEntry
	max    int
	subs   map[chan logEntry]struct{}
	closed bool
}

func newLogBuffer(max int) *logBuffer {
	if max <= 0 {
		max = 500
	}
	return &logBuffer{max: max, subs: map[chan logEntry]struct{}{}}
}

func (b *logBuffer) add(level, msg string) {
	b.mu.Lock()
	b.seq++
	e := logEntry{
		Seq:   b.seq,
		Time:  time.Now().Format("15:04:05"),
		Level: level,
		Msg:   msg,
	}
	b.lines = append(b.lines, e)
	if len(b.lines) > b.max {
		b.lines = b.lines[len(b.lines)-b.max:]
	}
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
			// Subscriber is behind; it keeps the lines it already has and will
			// resync from the ring on its next reconnect.
		}
	}
	b.mu.Unlock()
}

// subscribe returns a channel plus the current backlog to replay first, so a
// freshly opened page immediately shows recent history.
func (b *logBuffer) subscribe(backlog int) (<-chan logEntry, []logEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan logEntry, 128)
	b.subs[ch] = struct{}{}
	if backlog > len(b.lines) {
		backlog = len(b.lines)
	}
	replay := make([]logEntry, backlog)
	copy(replay, b.lines[len(b.lines)-backlog:])
	return ch, replay
}

func (b *logBuffer) unsubscribe(ch <-chan logEntry) {
	b.mu.Lock()
	for sub := range b.subs {
		if sub == ch {
			delete(b.subs, sub)
			close(sub)
			break
		}
	}
	b.mu.Unlock()
}

func (b *logBuffer) recent(limit int) []logEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	if limit <= 0 || limit > len(b.lines) {
		limit = len(b.lines)
	}
	out := make([]logEntry, limit)
	copy(out, b.lines[len(b.lines)-limit:])
	return out
}

// logf records one event. The server-wide logger exists so task progress and
// request outcomes show up on the live log page without extra plumbing.
func (s *Server) logf(level, format string, args ...any) {
	if s.logs == nil {
		return
	}
	s.logs.add(level, fmt.Sprintf(format, args...))
}

func (s *Server) handleLogStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	backlog, _ := strconv.Atoi(r.URL.Query().Get("backlog"))
	if backlog <= 0 {
		backlog = 200
	}
	ch, replay := s.logs.subscribe(backlog)
	defer s.logs.unsubscribe(ch)

	for _, e := range replay {
		fmt.Fprintf(w, "id: %d\ndata: %s\n\n", e.Seq, logEntryJSON(e))
	}
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "id: %d\ndata: %s\n\n", e.Seq, logEntryJSON(e))
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func logEntryJSON(e logEntry) string {
	b, err := json.Marshal(e)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func (s *Server) handleLogsRecent(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 300
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": s.logs.recent(limit)})
}
