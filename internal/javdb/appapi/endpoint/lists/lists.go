package lists

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
)

const (
	movieActionAdd    = "add"
	movieActionRemove = "remove"
)

// ListsEndpoint 提供用户列表与相关列表 capability。
type ListsEndpoint struct {
	c *client.Client
}

// NewLists 用共享 transport 构造 lists capability。
func NewLists(c *client.Client) *ListsEndpoint {
	return &ListsEndpoint{c: c}
}

// MyLists GET /api/v1/lists — sort_by is required by the server.
func (e *ListsEndpoint) MyLists(page, limit int, sortBy string) (model.SearchResult, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if sortBy == "" {
		sortBy = "created"
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSON("/api/v1/lists", map[string]string{
		"page":    strconv.Itoa(page),
		"limit":   strconv.Itoa(limit),
		"sort_by": sortBy,
	}, &data); err != nil {
		return nil, err
	}
	return model.SearchResult(data), nil
}

// ListInfo GET /api/v1/lists/{id} — full payload (list, is_creator, …).
func (e *ListsEndpoint) ListInfo(listID string) (map[string]any, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSON("/api/v1/lists/"+listID, nil, &data); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for k, v := range data {
		var x any
		_ = json.Unmarshal(v, &x)
		out[k] = x
	}
	return out, nil
}

// RelatedLists GET /api/v1/lists/related?movie_id=
func (e *ListsEndpoint) RelatedLists(movieID string, page, limit int) (model.SearchResult, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSON("/api/v1/lists/related", map[string]string{
		"movie_id": movieID,
		"page":     strconv.Itoa(page),
		"limit":    strconv.Itoa(limit),
	}, &data); err != nil {
		return nil, err
	}
	return model.SearchResult(data), nil
}

// SimpleListsContext GET /api/v1/lists/simple?movie_id= — 带取消信号查询影片所属片单。
func SimpleListsContext(e *ListsEndpoint, ctx context.Context, movieID string) ([]model.SimpleList, error) {
	id, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Lists []model.SimpleList `json:"lists"`
	}
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/simple", map[string]string{
		"movie_id": id,
	}, &payload); err != nil {
		return nil, err
	}
	return payload.Lists, nil
}

// AddToListContext POST /api/v1/lists/{id}/movie_actions (name=add) — 带取消信号将影片加入指定片单。
func AddToListContext(e *ListsEndpoint, ctx context.Context, listID, movieID string) error {
	return e.movieActionContext(ctx, listID, movieID, movieActionAdd)
}

// RemoveFromListContext POST /api/v1/lists/{id}/movie_actions (name=remove) — 带取消信号将影片从指定片单移出。
func RemoveFromListContext(e *ListsEndpoint, ctx context.Context, listID, movieID string) error {
	return e.movieActionContext(ctx, listID, movieID, movieActionRemove)
}

func (e *ListsEndpoint) movieActionContext(ctx context.Context, listID, movieID, action string) error {
	lid, err := validateListResourceID("list_id", listID)
	if err != nil {
		return err
	}
	mid, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return err
	}
	return e.c.PostFormJSONContext(ctx, "/api/v1/lists/"+url.PathEscape(lid)+"/movie_actions", map[string]string{
		"movie_id": mid,
		"name":     action,
	}, nil)
}

func validateListResourceID(label, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "/?#\\ \t\r\n") {
		return "", fmt.Errorf("invalid %s", label)
	}
	return trimmed, nil
}
