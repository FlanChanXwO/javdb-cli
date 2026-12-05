// Package web provides an optional local HTTP API and browser UI on top of the
// public SDK. It is opt-in: the CLI does not listen on any port unless `javdb web`
// is started. All upstream JavDB traffic remains outbound through the SDK.
package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/session"
	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
)

//go:embed static/index.html static/app.js static/style.css
var staticFS embed.FS

// assetVersion changes on each process start so browsers always fetch the
// freshly embedded UI after a rebuild instead of serving a stale cached one.
var assetVersion = strconv.FormatInt(time.Now().UnixMilli(), 36)

// Server serves the embedded browser UI and a small JSON API backed by SDK methods.
type Server struct {
	client  *session.Client
	options *session.Options
	tasks   *taskManager
	logs    *logBuffer
	handler http.Handler
	// batchMu ensures only one batch/export task talks to JavDB at a time, so
	// concurrent user actions can never turn into high-frequency scraping.
	batchMu sync.Mutex
	// authMu serializes account-store mutations: auth.json is a read-modify-write
	// snapshot, so overlapping requests could otherwise drop each other's changes.
	authMu sync.Mutex
	// upstreamMu/lastUpstream pace interactive requests so a burst of clicks
	// cannot outrun the documented human-like cadence.
	upstreamMu   sync.Mutex
	lastUpstream time.Time
	// listenHost is the host part of --addr, used by the Host allow-list so a
	// deliberately non-loopback bind keeps working while DNS rebinding does not.
	listenHost string
	// allowedHosts is the concrete set of Host header values accepted once the
	// bind address is known. It is nil until Run, where the address is final.
	allowedHosts map[string]bool
	// imageClient fetches covers and thumbnails for the browser. It shares the
	// session's resolved proxy, so images work wherever SDK requests work.
	imageClient *http.Client
}

// New builds a Server. The client is created through the CLI session so the web
// UI reuses the same config.toml, auth.json, device UUID and host selection.
func New(client *session.Client, options *session.Options) (*Server, error) {
	assets, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	s := &Server{
		client: client, options: options, tasks: newTaskManager(), logs: newLogBuffer(500),
		imageClient: newImageClient(client.Proxy()),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/options", s.handleOptions)
	mux.HandleFunc("GET /api/search", s.paced(s.handleSearch))
	mux.HandleFunc("GET /api/detail", s.paced(s.handleDetail))
	mux.HandleFunc("GET /api/magnets", s.paced(s.handleMagnets))
	mux.HandleFunc("GET /api/comments", s.paced(s.handleComments))
	mux.HandleFunc("GET /api/assets", s.paced(s.handleAssets))
	mux.HandleFunc("GET /api/related-lists", s.paced(s.handleRelatedLists))
	mux.HandleFunc("GET /api/list-info", s.paced(s.handleListInfo))
	mux.HandleFunc("GET /api/list-movies", s.paced(s.handleListMovies))
	mux.HandleFunc("GET /api/auth/accounts", s.handleAuthAccounts)
	mux.HandleFunc("POST /api/auth/login", s.paced(s.handleAuthLogin))
	mux.HandleFunc("POST /api/auth/use", s.handleAuthUse)
	mux.HandleFunc("POST /api/auth/remove", s.handleAuthRemove)
	mux.HandleFunc("GET /api/auth/check", s.paced(s.handleAuthCheck))
	mux.HandleFunc("GET /api/config", s.handleConfigGet)
	mux.HandleFunc("POST /api/config", s.handleConfigSet)
	mux.HandleFunc("GET /api/browse", s.paced(s.handleBrowse))
	mux.HandleFunc("GET /api/tags", s.paced(s.handleTags))
	mux.HandleFunc("GET /api/entity", s.paced(s.handleEntity))
	mux.HandleFunc("GET /api/rankings", s.paced(s.handleRankings))
	mux.HandleFunc("GET /api/top250", s.paced(s.handleTop250))
	mux.HandleFunc("GET /api/my-lists", s.paced(s.handleMyLists))
	mux.HandleFunc("GET /api/user", s.paced(s.handleUserList))
	mux.HandleFunc("POST /api/mark", s.paced(s.handleMark))
	mux.HandleFunc("POST /api/unmark", s.paced(s.handleUnmark))
	mux.HandleFunc("POST /api/export-all", s.handleExportAll)
	mux.HandleFunc("POST /api/magnets-export", s.handleMagnetsExport)
	mux.HandleFunc("GET /api/tasks", s.handleTasksList)
	mux.HandleFunc("POST /api/tasks", s.handleTaskCreate)
	mux.HandleFunc("GET /api/tasks/{id}", s.handleTaskGet)
	mux.HandleFunc("POST /api/tasks/{id}/cancel", s.handleTaskCancel)
	mux.HandleFunc("GET /api/tasks/{id}/download", s.handleTaskDownload)
	mux.HandleFunc("POST /api/tasks/{id}/delete", s.handleTaskDelete)
	mux.HandleFunc("GET /api/tasks/{id}/detail", s.handleTaskDetail)
	mux.HandleFunc("GET /api/logs", s.handleLogsRecent)
	mux.HandleFunc("GET /api/logs/stream", s.handleLogStream)
	mux.HandleFunc("GET /api/image", s.handleImage)
	// Static assets must not be cached: the UI is embedded in the binary and
	// changes on every rebuild, while browsers would otherwise keep stale JS.
	fileServer := http.FileServer(http.FS(assets))
	noCache := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
			next.ServeHTTP(w, r)
		})
	}
	indexHTML, _ := staticFS.ReadFile("static/index.html")
	indexHTML = []byte(strings.ReplaceAll(string(indexHTML), "__ASSET_VER__", assetVersion))
	mux.Handle("/", noCache(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(indexHTML)
			return
		}
		fileServer.ServeHTTP(w, r)
	})))
	s.handler = recoverMiddleware(s.guard(mux))
	s.logf("info", "本地 Web 服务已就绪，等待请求")
	return s, nil
}

// Handler exposes the root handler (used by tests and embedding callers).
func (s *Server) Handler() http.Handler { return s.handler }

// Run starts the HTTP server on addr until ctx is cancelled. Graceful shutdown
// uses a 5s timeout so in-flight API calls to JavDB can finish.
func (s *Server) Run(ctx context.Context, addr string) error {
	// Remember the explicitly configured host so the guard allows a non-loopback
	// bind while still rejecting DNS-rebinding Host headers. The address is only
	// final here, so the accepted Host set is derived once, before listening.
	s.listenHost = hostOnly(addr)
	s.allowedHosts = buildAllowedHosts(addr)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- httpServer.ListenAndServe() }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return nil
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	authed := s.client.Token() != ""
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"authenticated": authed,
		"message":       "local web API is running",
	})
}

func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"zones": []map[string]string{
			{"value": "", "label": "全部 / All"},
			{"value": "censored", "label": "Censored"},
			{"value": "uncensored", "label": "Uncensored"},
			{"value": "western", "label": "Western"},
			{"value": "fc2", "label": "FC2"},
		},
		"types": []map[string]string{
			{"value": "movie", "label": "影片 / Movies"},
			{"value": "code", "label": "番号 / Codes"},
			{"value": "series", "label": "系列 / Series"},
			{"value": "actor", "label": "演员 / Actors"},
			{"value": "maker", "label": "片商 / Makers"},
			{"value": "director", "label": "导演 / Directors"},
			{"value": "list", "label": "片单 / Lists"},
		},
		"sorts": []map[string]string{
			{"value": "", "label": "默认 / Default"},
			{"value": "relevance", "label": "Relevance"},
			{"value": "release", "label": "Release date"},
			{"value": "score", "label": "Score"},
			{"value": "update", "label": "Recently updated"},
			{"value": "hit", "label": "Popularity"},
		},
		"filters": []map[string]string{
			{"value": "", "label": "无 / None"},
			{"value": "can_play", "label": "Can play"},
			{"value": "magnets", "label": "Has magnets"},
			{"value": "subtitle", "label": "Has subtitle"},
			{"value": "single", "label": "Single"},
		},
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "query parameter q is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	opt := javdb.SearchOptions{
		Page:     page,
		Limit:    limit,
		Zone:     r.URL.Query().Get("zone"),
		Sort:     r.URL.Query().Get("sort"),
		FilterBy: r.URL.Query().Get("filter_by"),
		Type:     r.URL.Query().Get("type"),
	}
	res, err := s.client.Search(r.Context(), q, opt)
	if err != nil {
		s.logf("error", "搜索「%s」失败：%v", q, err)
		writeAPIError(w, err)
		return
	}
	key := searchTypeKey(opt.Type)
	items := res.Named(key)
	if opt.Type == "" || opt.Type == "movie" {
		items = res.Movies()
	}
	s.logf("info", "搜索「%s」第 %d 页 → %d 条", q, normalizedPage(page), len(items))
	writeJSON(w, http.StatusOK, map[string]any{
		"keyword": q,
		"key":     key,
		"page":    normalizedPage(page),
		"items":   nonNil(items),
	})
}

func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	detail, err := s.client.MovieDetail(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleMagnets(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	magnets, err := s.client.MovieMagnets(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	cnsub := r.URL.Query().Get("cnsub") == "true"
	hd := r.URL.Query().Get("hd") == "true"
	minSize, _ := strconv.Atoi(r.URL.Query().Get("min_size"))
	magnets = javdb.FilterMagnets(magnets, cnsub, hd, minSize)
	best := r.URL.Query().Get("best") == "true"
	if best {
		magnets = javdb.RankMagnets(magnets, 1)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": nonNil(magnets),
		"uris":  magnetURIs(magnets),
	})
}

func (s *Server) handleComments(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.client.MovieComments(r.Context(), id, page, limit)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

func (s *Server) handleAssets(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	items, err := s.client.MovieAssets(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
}

// handleRelatedLists returns public playlists that contain a movie.
func (s *Server) handleRelatedLists(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	res, err := s.client.RelatedLists(r.Context(), id, page, limit)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": nonNil(res.Named("lists")),
		"page":  normalizedPage(page),
	})
}

// handleListInfo returns the metadata of a playlist.
func (s *Server) handleListInfo(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	info, err := s.client.ListInfo(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// handleListMovies returns one page of movies inside a playlist.
func (s *Server) handleListMovies(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "query parameter id is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	opt := javdb.EntityMoviesOptions{
		Zone:  r.URL.Query().Get("zone"),
		Page:  page,
		Limit: limit,
		Sort:  r.URL.Query().Get("sort"),
		Order: r.URL.Query().Get("order"),
	}
	res, err := s.client.EntityMovies(r.Context(), "list", id, opt)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": nonNil(res.Movies()),
		"page":  normalizedPage(page),
	})
}

func searchTypeKey(t string) string {
	switch t {
	case "code":
		return "codes"
	case "series":
		return "series"
	case "actor":
		return "actors"
	case "maker":
		return "makers"
	case "director":
		return "directors"
	case "list":
		return "lists"
	default:
		return "movies"
	}
}

func magnetURIs(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if uri := javdb.MagnetURI(item); uri != "" {
			out = append(out, uri)
		}
	}
	return out
}

func normalizedPage(page int) int {
	if page <= 0 {
		return 1
	}
	return page
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": message})
}

// writeAPIError maps SDK errors into stable HTTP statuses.
func writeAPIError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	var authErr *javdb.AuthRequired
	if errors.As(err, &authErr) {
		status = http.StatusUnauthorized
	}
	var loginErr *session.LoginError
	if errors.As(err, &loginErr) {
		status = http.StatusUnauthorized
	}
	writeError(w, status, fmt.Sprintf("%v", err))
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, http.StatusInternalServerError, fmt.Sprintf("internal error: %v", rec))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
