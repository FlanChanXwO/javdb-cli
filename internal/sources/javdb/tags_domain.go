package javdb

import (
	"context"

	browseendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// Fetch 读取指定分区的双语标签目录。
func (d tagsDomain) Fetch(ctx context.Context, zone string) (*tag.Doc, error) {
	return browseendpoint.FetchTaxonomyContext(d.c.api.Browse, ctx, zone)
}
