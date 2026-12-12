package lists

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
)

const (
	movieActionAdd    = "add"
	movieActionRemove = "remove"
)

// Endpoint 提供用户列表与相关列表端点。
type Endpoint struct {
	c *client.Client
}

// New 用共享 transport 构造 lists端点。
func New(c *client.Client) *Endpoint {
	return &Endpoint{c: c}
}

// MyLists 携带取消信号请求 GET /api/v1/lists。
func (e *Endpoint) MyLists(ctx context.Context, page, limit int, sortBy string) (model.PagePayload, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = javdbapi.DefaultListLimit
	}
	if sortBy == "" {
		sortBy = javdbapi.SortCreationTime
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists", map[string]string{
		"page":    strconv.Itoa(page),
		"limit":   strconv.Itoa(limit),
		"sort_by": sortBy,
	}, &data); err != nil {
		return nil, err
	}
	return model.PagePayload(data), nil
}

// ListInfo 携带取消信号请求 GET /api/v1/lists/{id}。
func (e *Endpoint) ListInfo(ctx context.Context, listID string) (map[string]any, error) {
	var data jsonx.Object
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/"+listID, nil, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// RelatedLists 携带取消信号请求 GET /api/v1/lists/related?movie_id=。
func (e *Endpoint) RelatedLists(ctx context.Context, movieID string, page, limit int) (model.PagePayload, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = javdbapi.DefaultListLimit
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/related", map[string]string{
		"movie_id": movieID,
		"page":     strconv.Itoa(page),
		"limit":    strconv.Itoa(limit),
	}, &data); err != nil {
		return nil, err
	}
	return model.PagePayload(data), nil
}

// SimpleLists 携带取消信号请求 GET /api/v1/lists/simple?movie_id=。
func (e *Endpoint) SimpleLists(ctx context.Context, movieID string) ([]list.Membership, error) {
	id, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Lists []list.Membership `json:"lists"`
	}
	if err := e.c.GetJSONContext(ctx, "/api/v1/lists/simple", map[string]string{
		"movie_id": id,
	}, &payload); err != nil {
		return nil, err
	}
	return payload.Lists, nil
}

// AddToList 携带取消信号将影片加入指定片单（单次发送，不自动重试）。
func (e *Endpoint) AddToList(ctx context.Context, listID, movieID string) error {
	return e.movieAction(ctx, listID, movieID, movieActionAdd)
}

// RemoveFromList 携带取消信号将影片从指定片单移出（单次发送，不自动重试）。
func (e *Endpoint) RemoveFromList(ctx context.Context, listID, movieID string) error {
	return e.movieAction(ctx, listID, movieID, movieActionRemove)
}

// movieAction 校验片单与影片 ID，并单次提交变更。
func (e *Endpoint) movieAction(ctx context.Context, listID, movieID, action string) error {
	lid, err := validateListResourceID("list_id", listID)
	if err != nil {
		return err
	}
	mid, err := validateListResourceID("movie_id", movieID)
	if err != nil {
		return err
	}
	return e.c.PostFormJSONOnceContext(ctx, "/api/v1/lists/"+url.PathEscape(lid)+"/movie_actions", map[string]string{
		"movie_id": mid,
		"name":     action,
	}, nil)
}

// validateListResourceID 排除会改变请求路径的字符。
func validateListResourceID(label, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "/?#\\ \t\r\n") {
		return "", fmt.Errorf("invalid %s", label)
	}
	return trimmed, nil
}
