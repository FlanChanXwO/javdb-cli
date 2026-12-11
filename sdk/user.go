package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/user"
)

// WatchedMovies returns all watched (看過) movies.
func (c *Client) WatchedMovies(ctx context.Context) ([]map[string]any, error) {
	return user.WatchedMoviesContext(appapi.GetCapabilities(c.api).User, ctx)
}

// WantMovies returns all want_watch (想看) movies.
func (c *Client) WantMovies(ctx context.Context) ([]map[string]any, error) {
	return user.WantMoviesContext(appapi.GetCapabilities(c.api).User, ctx)
}

// Mark marks a movie watched or want_watch.
func (c *Client) Mark(ctx context.Context, movieID, status string, score int, content string) (map[string]any, error) {
	return user.MarkContext(appapi.GetCapabilities(c.api).User, ctx, movieID, status, score, content)
}

// Unmark removes the user's review mark.
func (c *Client) Unmark(ctx context.Context, movieID string) (bool, error) {
	return user.UnmarkContext(appapi.GetCapabilities(c.api).User, ctx, movieID)
}

// Collected returns a user collection kind.
func (c *Client) Collected(ctx context.Context, kind string) ([]map[string]any, error) {
	return user.CollectedContext(appapi.GetCapabilities(c.api).User, ctx, kind)
}

// RecentViewed returns recently viewed movies.
func (c *Client) RecentViewed(ctx context.Context) ([]map[string]any, error) {
	return user.RecentViewedContext(appapi.GetCapabilities(c.api).User, ctx)
}
