package lists

import (
	"context"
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

// Requester 定义片单上下文操作所需的最小签名请求接口。
type Requester interface {
	GetJSONContext(ctx context.Context, path string, params map[string]string, dest any) error
	PostFormJSONOnceContext(ctx context.Context, path string, form map[string]string, dest any) error
}

// SimpleList 表示 GET /api/v1/lists/simple 返回的单条用户片单及影片归属状态。
type SimpleList struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Privacy     string `json:"privacy,omitempty"`
	IsDefault   bool   `json:"is_default"`
	MoviesCount int    `json:"movies_count"`
	HasMovie    bool   `json:"has_movie"`
}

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
	return MyListsContext(e, context.Background(), page, limit, sortBy)
}

// MyListsContext 携带取消信号请求 GET /api/v1/lists。
func MyListsContext(e *ListsEndpoint, ctx context.Context, page, limit int, sortBy string) (model.SearchResult, error) {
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
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists", map[string]string{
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
	return ListInfoContext(e, context.Background(), listID)
}

// ListInfoContext 携带取消信号请求 GET /api/v1/lists/{id}。
func ListInfoContext(e *ListsEndpoint, ctx context.Context, listID string) (map[string]any, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/"+listID, nil, &data); err != nil {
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
	return RelatedListsContext(e, context.Background(), movieID, page, limit)
}

// RelatedListsContext 携带取消信号请求 GET /api/v1/lists/related?movie_id=。
func RelatedListsContext(e *ListsEndpoint, ctx context.Context, movieID string, page, limit int) (model.SearchResult, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/related", map[string]string{
		"movie_id": movieID,
		"page":     strconv.Itoa(page),
		"limit":    strconv.Itoa(limit),
	}, &data); err != nil {
		return nil, err
	}
	return model.SearchResult(data), nil
}

// SimpleListsContext 携带取消信号请求 GET /api/v1/lists/simple?movie_id=。
func SimpleListsContext(r Requester, ctx context.Context, movieID string) ([]SimpleList, error) {
	id, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Lists []SimpleList `json:"lists"`
	}
	if err := r.GetJSONContext(ctx, "/api/v1/lists/simple", map[string]string{
		"movie_id": id,
	}, &payload); err != nil {
		return nil, err
	}
	return payload.Lists, nil
}

// AddToListContext 携带取消信号将影片加入指定片单（单次发送，不自动重试）。
func AddToListContext(r Requester, ctx context.Context, listID, movieID string) error {
	return movieActionContext(r, ctx, listID, movieID, movieActionAdd)
}

// RemoveFromListContext 携带取消信号将影片从指定片单移出（单次发送，不自动重试）。
func RemoveFromListContext(r Requester, ctx context.Context, listID, movieID string) error {
	return movieActionContext(r, ctx, listID, movieID, movieActionRemove)
}

func movieActionContext(r Requester, ctx context.Context, listID, movieID, action string) error {
	lid, err := validateListResourceID("list_id", listID)
	if err != nil {
		return err
	}
	mid, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return err
	}
	return r.PostFormJSONOnceContext(ctx, "/api/v1/lists/"+url.PathEscape(lid)+"/movie_actions", map[string]string{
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
