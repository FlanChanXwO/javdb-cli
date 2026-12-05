package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
)

func sessionNew(options *session.Options, token string) (*session.Client, error) {
	return session.New(options, token)
}

// ---------- Auth ----------

func (s *Server) handleAuthAccounts(w http.ResponseWriter, r *http.Request) {
	_, store, err := authstore.Open()
	if err != nil {
		writeAPIError(w, err)
		return
	}
	type account struct {
		UserID    int64  `json:"user_id"`
		Username  string `json:"username"`
		IsDefault bool   `json:"is_default"`
		HasToken  bool   `json:"has_token"`
	}
	accounts := make([]account, 0, len(store.Accounts))
	for _, a := range store.Accounts {
		accounts = append(accounts, account{
			UserID: a.UserID, Username: a.Username,
			IsDefault: a.UserID == store.DefaultUserID, HasToken: a.Token != "",
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": accounts})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Use      *bool  `json:"use"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	use := true
	if req.Use != nil {
		use = *req.Use
	}

	c, err := sessionNew(s.options, "")
	if err != nil {
		writeAPIError(w, err)
		return
	}
	token, err := c.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	userID, name, err := c.ResolveUserID(r.Context())
	if err != nil {
		writeAPIError(w, err)
		return
	}
	if name == "" {
		name = req.Username
	}
	// Serialize the read-modify-write on auth.json: two concurrent logins or
	// account switches must not overwrite each other's committed state. The
	// update itself re-reads the file, so a snapshot captured earlier in this
	// request cannot roll back accounts added in the meantime.
	s.authMu.Lock()
	defer s.authMu.Unlock()
	account := auth.Account{
		UserID: userID, Username: name, Password: req.Password, Token: token,
	}
	if err := authstore.Update(func(store *auth.Store) error {
		store.Upsert(account, use)
		return nil
	}); err != nil {
		writeAPIError(w, err)
		return
	}
	if use {
		s.client.SwitchAccount(account)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "user_id": userID, "username": name,
	})
}

func (s *Server) handleAuthUse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	s.authMu.Lock()
	defer s.authMu.Unlock()
	var acc auth.Account
	err := authstore.Update(func(store *auth.Store) error {
		if err := store.Use(req.UserID); err != nil {
			return err
		}
		// Read the account back inside the same update, so the client is
		// pointed at exactly what was just committed.
		current, err := store.Get(req.UserID)
		if err != nil {
			return err
		}
		acc = current
		return nil
	})
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeAPIError(w, err)
		return
	}
	// Switch the whole auth state, not just the token, so an automatic re-login
	// later refreshes this account instead of the one captured at startup.
	s.client.SwitchAccount(acc)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAuthRemove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	s.authMu.Lock()
	defer s.authMu.Unlock()
	var next auth.Account
	err := authstore.Update(func(store *auth.Store) error {
		if err := store.Remove(req.UserID); err != nil {
			return err
		}
		// Whatever is left becomes the active account; an empty store leaves the
		// client logged out rather than pointing at the removed account.
		if acc, err := store.Default(); err == nil {
			next = acc
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeAPIError(w, err)
		return
	}
	s.client.SwitchAccount(next)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAuthCheck(w http.ResponseWriter, r *http.Request) {
	if s.client.Token() == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "not logged in"})
		return
	}
	err := s.client.CheckAuth(r.Context())
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---------- Config ----------

func (s *Server) handleConfigGet(w http.ResponseWriter, r *http.Request) {
	path, err := paths.ConfigPath()
	if err != nil {
		writeAPIError(w, err)
		return
	}
	cfg, err := settings.LoadFile(path)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"host": cfg.Host, "lang": cfg.Lang,
		"auto_relogin": cfg.AutoRelogin,
		"has_proxy":    cfg.HTTPSProxy != "",
		"config_path":  path,
	})
}

func (s *Server) handleConfigSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	path, err := paths.ConfigPath()
	if err != nil {
		writeAPIError(w, err)
		return
	}
	cfg, err := settings.LoadFile(path)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	switch strings.ToLower(req.Key) {
	case "host":
		cfg.Host = req.Value
	case "lang":
		cfg.Lang = req.Value
	case "https_proxy":
		cfg.HTTPSProxy = req.Value
	case "auto_relogin":
		cfg.AutoRelogin = strings.EqualFold(req.Value, "true") || req.Value == "1"
	default:
		writeError(w, http.StatusBadRequest, "unsupported config key: "+req.Key)
		return
	}
	if err := settings.SaveFile(path, cfg); err != nil {
		writeAPIError(w, err)
		return
	}
	// Apply the new policy to the live client only after the file is on disk:
	// if saving fails, the running client must not silently disagree with the
	// config the UI still reports.
	if strings.EqualFold(req.Key, "auto_relogin") {
		s.client.SetAutoRelogin(cfg.AutoRelogin)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---------- Discovery / browse ----------

func (s *Server) handleBrowse(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	opt := javdb.BrowseOptions{
		Zone: q.Get("zone"), Year: q.Get("year"), Month: q.Get("month"),
		Sort: q.Get("sort"), Order: q.Get("order"), Page: page, Limit: limit,
	}
	if v := q.Get("tag"); v != "" {
		opt.TagIDs = strings.Split(v, ",")
	}
	if v := q.Get("main"); v != "" {
		opt.Main = strings.Split(v, ",")
	}
	res, err := s.client.Browse(r.Context(), opt)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": nonNil(res.Movies()), "page": normalizedPage(page),
	})
}

func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	zone := r.URL.Query().Get("zone")
	if zone == "" {
		zone = "censored"
	}
	force := r.URL.Query().Get("refresh") == "true"
	doc, _, err := s.client.LoadOrRefreshTaxonomy(r.Context(), zone, force)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

// handleEntity resolves a name/id to an entity, returns its detail and one page of movies.
func (s *Server) handleEntity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind := q.Get("kind")
	ref := q.Get("ref")
	if kind == "" || ref == "" {
		writeError(w, http.StatusBadRequest, "kind and ref are required")
		return
	}
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	id, err := s.client.ResolveEntity(r.Context(), kind, ref, q.Get("zone"))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	detail, err := s.client.EntityDetail(r.Context(), kind, id)
	if err != nil {
		detail = map[string]any{"id": id}
	}
	opt := javdb.EntityMoviesOptions{
		Zone: q.Get("zone"), Page: page, Limit: limit,
		Sort: q.Get("sort"), Order: q.Get("order"),
	}
	res, err := s.client.EntityMovies(r.Context(), kind, id, opt)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"kind": kind, "id": id, "detail": detail,
		"items": nonNil(res.Movies()), "page": normalizedPage(page),
	})
}

// rankingZone normalizes the zone filter for movie and playback rankings. The
// upstream endpoint rejects a missing type/filter_by outright, so an omitted
// value falls back to the default zone instead of failing the whole tab.
func rankingZone(raw string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "":
		return "censored", true
	case "censored", "uncensored", "western", "fc2":
		return v, true
	}
	return "", false
}

// rankingPeriod normalizes the period for every ranking kind. Empty means the
// default window; unknown values are rejected instead of being forwarded as-is.
// year only applies to movie rankings, so actor/playback callers clamp it.
func rankingPeriod(raw string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "":
		return "week", true
	case "day", "week", "month", "year":
		return v, true
	}
	return "", false
}

func (s *Server) handleRankings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind := strings.ToLower(strings.TrimSpace(q.Get("kind")))
	if kind == "" {
		kind = "movies"
	}
	// Playback rankings use filter_by upstream, movie rankings use type. Only
	// fall back when type is absent, so a genuinely invalid value still 400s
	// instead of being silently replaced by the default zone.
	rawZone := q.Get("type")
	if strings.TrimSpace(rawZone) == "" {
		rawZone = q.Get("filter_by")
	}
	zone, ok := rankingZone(rawZone)
	if !ok {
		writeError(w, http.StatusBadRequest, "type must be one of censored|uncensored|western|fc2")
		return
	}
	period, ok := rankingPeriod(q.Get("period"))
	if !ok {
		writeError(w, http.StatusBadRequest, "period must be one of day|week|month|year")
		return
	}
	switch kind {
	case "actors":
		res, err := s.client.RankingsActors(r.Context(), period)
		if err != nil {
			writeAPIError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"kind": kind, "items": nonNil(res.Named("actors"))})
	case "playback":
		// Playback rankings only offer daily/weekly/monthly windows.
		if period == "year" {
			period = "month"
		}
		res, err := s.client.RankingsPlayback(r.Context(), zone, period)
		if err != nil {
			writeAPIError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"kind": kind, "items": nonNil(res.Named("movies"))})
	case "movies":
		res, err := s.client.RankingsMovies(r.Context(), zone, period)
		if err != nil {
			writeAPIError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"kind": "movies", "items": nonNil(res.Named("movies"))})
	default:
		writeError(w, http.StatusBadRequest, "kind must be one of movies|actors|playback")
	}
}

func (s *Server) handleTop250(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startRank, _ := strconv.Atoi(q.Get("from"))
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	res, err := s.client.Top250(r.Context(), q.Get("zone"), q.Get("year"), startRank, page, limit, q.Get("ignore_watched") == "true")
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(res.Named("movies"))})
}

func (s *Server) handleMyLists(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	res, err := s.client.MyLists(r.Context(), page, limit, q.Get("sort_by"))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(res.Named("lists"))})
}

func (s *Server) handleUserList(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	var items []map[string]any
	var err error
	switch kind {
	case "watched":
		items, err = s.client.WatchedMovies(r.Context())
	case "want":
		items, err = s.client.WantMovies(r.Context())
	case "recent":
		items, err = s.client.RecentViewed(r.Context())
	case "actors", "series", "codes", "makers", "directors":
		items, err = s.client.Collected(r.Context(), kind)
	default:
		writeError(w, http.StatusBadRequest, "unknown user list kind")
		return
	}
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kind": kind, "items": nonNil(items)})
}

func (s *Server) handleMark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Score   int    `json:"score"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.ID == "" || (req.Status != "watched" && req.Status != "want_watch") {
		writeError(w, http.StatusBadRequest, "id and valid status are required")
		return
	}
	res, err := s.client.Mark(r.Context(), req.ID, req.Status, req.Score, req.Content)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
}

func (s *Server) handleUnmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	ok, err := s.client.Unmark(r.Context(), req.ID)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": ok})
}
