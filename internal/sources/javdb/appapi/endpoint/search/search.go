package search

import (
	"context"
	"encoding/json"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// SearchEndpoint 提供 /api/v2/search capability。
type SearchEndpoint struct {
	c *client.Client
}

// NewSearch 用共享 transport 构造 search capability。
func NewSearch(c *client.Client) *SearchEndpoint {
	return &SearchEndpoint{c: c}
}

// SearchContext calls GET /api/v2/search with an explicit context.
func (e *SearchEndpoint) SearchContext(ctx context.Context, opt native.SearchQuery) (model.SearchResult, error) {
	params := BuildSearchParams(opt)
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v2/search", params, &data); err != nil {
		return nil, err
	}
	return model.SearchResult(data), nil
}
