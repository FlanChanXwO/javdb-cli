package javdb

import (
	"context"

	browseendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// tagsDomain 通过共享源客户端提供分区标签目录读取能力。
type tagsDomain struct {
	tag.Reader
	c *Client
}

// Tags 返回共享源客户端的 Tags 领域能力。
func (c *Client) Tags() tag.Reader { return tagsDomain{c: c} }

// Fetch 读取指定分区的双语标签目录。
func (d tagsDomain) Fetch(ctx context.Context, zone string) (*tag.Doc, error) {
	return browseendpoint.FetchTaxonomyContext(d.c.api.Browse, ctx, zone)
}
