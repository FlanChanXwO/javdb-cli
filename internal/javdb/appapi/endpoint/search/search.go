package search

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// Endpoint 提供影片与实体搜索。
type Endpoint struct {
	client *client.Client
}

// New 使用共享客户端创建搜索端点。
func New(c *client.Client) *Endpoint {
	return &Endpoint{client: c}
}

// Search 查询一页搜索结果，保留全部响应维度。
func (e *Endpoint) Search(ctx context.Context, query javdbapi.SearchQuery) (model.PagePayload, error) {
	params := buildSearchParams(query)
	var data model.PagePayload
	err := e.client.GetJSONContext(ctx, "/api/v2/search", params, &data)
	return data, err
}
