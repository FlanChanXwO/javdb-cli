package movie

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/search"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// Endpoint 提供影片详情、磁力、评论与番号解析端点。
type Endpoint struct {
	c      *client.Client
	search *search.Endpoint
}

// New 用共享 transport 与 search capability 构造 movie端点。
func New(c *client.Client, search *search.Endpoint) *Endpoint {
	return &Endpoint{c: c, search: search}
}

// DetailResponse 保留同一响应的信封数据、影片字段与 HTTP 原文。
type DetailResponse struct {
	Data   map[string]json.RawMessage
	Fields map[string]any
	Raw    javdbapi.RawResponse
}

// Detail 请求影片详情并保留失败时仍可解码的字段。
func (e *Endpoint) Detail(ctx context.Context, movieID string) (DetailResponse, error) {
	data, raw, err := e.c.GetRawContext(ctx, "/api/v4/movies/"+movieID, nil)
	result := DetailResponse{Raw: raw}
	if len(data) == 0 || string(data) == "null" {
		return result, err
	}
	if decodeErr := json.Unmarshal(data, &result.Data); decodeErr != nil {
		return result, errors.Join(err, decodeErr)
	}
	fields := data
	if nested := result.Data["movie"]; len(nested) > 0 && string(nested) != "null" {
		fields = nested
	}
	var object jsonx.Object
	decodeErr := json.Unmarshal(fields, &object)
	result.Fields = object
	return result, errors.Join(err, decodeErr)
}

// MovieMagnets 携带取消信号获取影片磁力列表。
func (e *Endpoint) MovieMagnets(ctx context.Context, movieID string) ([]map[string]any, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/movies/"+movieID+"/magnets", nil, &data); err != nil {
		return nil, err
	}
	return jsonx.ObjectArray(data["magnets"]), nil
}

// MovieComments 获取影片评论的一页数据，并传播取消信号。
func (e *Endpoint) MovieComments(ctx context.Context, movieID string, page, limit int) ([]map[string]any, error) {
	params := movieCommentsParams(page, limit)
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/movies/"+movieID+"/reviews", params, &data); err != nil {
		return nil, err
	}
	return decodeMovieComments(data["reviews"]), nil
}

func movieCommentsParams(page, limit int) map[string]string {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		// 与 browse 等单页命令保持相同默认值；不会据此追加请求其他评论页。
		limit = javdbapi.DefaultReviewLimit
	}
	return map[string]string{
		"page":  strconv.Itoa(page),
		"limit": strconv.Itoa(limit),
	}
}

func decodeMovieComments(raw json.RawMessage) []map[string]any {
	items := jsonx.ObjectArray(raw)
	filtered := make([]map[string]any, 0, len(items))
	for _, item := range items {
		// 评论列表的上游数据可能带 null；向 CLI/SDK 暴露的结果只保留有效对象。
		if item != nil {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
