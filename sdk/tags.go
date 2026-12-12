package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// FetchTaxonomy retrieves the bilingual tag catalog for a zone.
func (c *Client) FetchTaxonomy(ctx context.Context, zone string) (*tag.Taxonomy, error) {
	return c.api.Browse.FetchTaxonomy(ctx, zone)
}
