package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/entity"
)

// EntityMoviesOptions re-export.
type EntityMoviesOptions = appapi.EntityMoviesOptions

// EntityMovies lists filmography for an entity kind.
func (c *Client) EntityMovies(ctx context.Context, kind, entityID string, opt EntityMoviesOptions) (SearchResult, error) {
	return entity.EntityMoviesContext(appapi.GetCapabilities(c.api).Entity, ctx, kind, entityID, opt)
}

// ResolveEntity resolves name/id to entity id.
func (c *Client) ResolveEntity(ctx context.Context, kind, ref, zone string) (string, error) {
	return entity.ResolveEntityContext(appapi.GetCapabilities(c.api).Entity, ctx, kind, ref, zone)
}

// EntityDetail fetches entity meta.
func (c *Client) EntityDetail(ctx context.Context, kind, id string) (map[string]any, error) {
	return entity.EntityDetailContext(appapi.GetCapabilities(c.api).Entity, ctx, kind, id)
}

// AllEntityMovies aggregates filmography pages.
func (c *Client) AllEntityMovies(ctx context.Context, kind, entityID string, opt EntityMoviesOptions, maxPages int) ([]map[string]any, error) {
	return entity.AllEntityMoviesContext(appapi.GetCapabilities(c.api).Entity, ctx, kind, entityID, opt, maxPages)
}
