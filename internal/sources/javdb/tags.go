package javdb

import (
	"context"

	browseendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// tagClient 通过共享源客户端提供分区标签目录读取能力。
type tagClient struct {
	tag.Reader
	client *Client
}

// Tags 返回共享源客户端的 Tags 领域能力。
func (c *Client) Tags() tag.Reader { return tagClient{client: c} }

// Fetch 读取指定分区的双语标签目录。
func (d tagClient) Fetch(ctx context.Context, zone string) (*tag.Taxonomy, error) {
	return browseendpoint.FetchTaxonomyContext(d.client.api.Browse, ctx, zone)
}
