package javdb

import (
	"context"

	entityendpoint "github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// ResolveEntity resolves an entity ID or name within a zone.
func (c *Client) ResolveEntity(ctx context.Context, kind, ref, zone string) (string, error) {
	return c.api.Entity.ResolveEntity(ctx, kind, ref, zone)
}

// GetEntity retrieves an entity by kind and ID.
func (c *Client) GetEntity(ctx context.Context, kind, id string) (entity.Entity, error) {
	v, err := c.api.Entity.EntityDetail(ctx, kind, id)
	return projectEntity(v), err
}

// ListEntityMovies retrieves one filtered page of an entity's movies.
func (c *Client) ListEntityMovies(ctx context.Context, kind, id string, opt javdbapi.EntityMoviesQuery) (movie.Page, error) {
	v, err := c.api.Entity.EntityMovies(ctx, kind, id, opt)
	return projectMoviePage(v), err
}

// AllEntityMovies collects matching movies up to the requested page limit.
func (c *Client) AllEntityMovies(ctx context.Context, kind, id string, opt javdbapi.EntityMoviesQuery, maxPages int) ([]movie.Movie, error) {
	v, err := entityendpoint.AllEntityMovies(c.api.Entity, ctx, kind, id, opt, maxPages)
	return projectMovies(v), err
}
