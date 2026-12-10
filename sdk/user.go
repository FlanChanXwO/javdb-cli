package javdb

import "context"

// WatchedMovies returns all watched (看過) movies.
func (c *Client) WatchedMovies(ctx context.Context) ([]map[string]any, error) {
	return c.api.WatchedMoviesContext(ctx)
}

// WantMovies returns all want_watch (想看) movies.
func (c *Client) WantMovies(ctx context.Context) ([]map[string]any, error) {
	return c.api.WantMoviesContext(ctx)
}

// Mark marks a movie watched or want_watch.
func (c *Client) Mark(ctx context.Context, movieID, status string, score int, content string) (map[string]any, error) {
	return c.api.MarkContext(ctx, movieID, status, score, content)
}

// Unmark removes the user's review mark.
func (c *Client) Unmark(ctx context.Context, movieID string) (bool, error) {
	return c.api.UnmarkContext(ctx, movieID)
}

// Collected returns a user collection kind.
func (c *Client) Collected(ctx context.Context, kind string) ([]map[string]any, error) {
	return c.api.CollectedContext(ctx, kind)
}

// RecentViewed returns recently viewed movies.
func (c *Client) RecentViewed(ctx context.Context) ([]map[string]any, error) {
	return c.api.RecentViewedContext(ctx)
}
