package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/movie"
)

// MovieDetail returns GET /api/v4/movies/{id} nested movie map.
func (c *Client) MovieDetail(ctx context.Context, movieID string) (map[string]any, error) {
	return c.api.MovieDetailContext(ctx, movieID)
}

// MovieMagnets returns GET /api/v1/movies/{id}/magnets (works anonymously).
func (c *Client) MovieMagnets(ctx context.Context, movieID string) ([]map[string]any, error) {
	return movie.MovieMagnetsContext(appapi.GetCapabilities(c.api).Movie, ctx, movieID)
}

// MovieComments returns one requested page from GET /api/v1/movies/{id}/reviews.
// It never follows later pages automatically.
func (c *Client) MovieComments(ctx context.Context, movieID string, page, limit int) ([]map[string]any, error) {
	return movie.MovieCommentsContext(appapi.GetCapabilities(c.api).Movie, ctx, movieID, page, limit)
}

// ResolveMovieID maps a printed number to internal id (search zone=all).
func (c *Client) ResolveMovieID(ctx context.Context, number string) (string, error) {
	return movie.ResolveMovieIDContext(appapi.GetCapabilities(c.api).Movie, ctx, number)
}
