package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/library"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// UpdateLibraryEntry submits watch status, score and review together.
func (c *Client) UpdateLibraryEntry(ctx context.Context, id string, r library.UpdateRequest) (movie.Review, error) {
	v, err := c.api.User.Mark(ctx, id, r.Status, r.Score, r.Content)
	return movie.Review{ID: sourceID(v["id"]), Content: scalar.String(v["content"]), Fields: v}, err
}

// RemoveLibraryEntry removes the current account's mark on a movie.
func (c *Client) RemoveLibraryEntry(ctx context.Context, id string) (bool, error) {
	return c.api.User.Unmark(ctx, id)
}

// AllWatched collects the account's watched movies across pages.
func (c *Client) AllWatched(ctx context.Context) ([]movie.Movie, error) {
	v, err := c.api.User.WatchedMovies(ctx)
	return projectMovies(v), err
}

// AllWantToWatch collects the account's watchlist across pages.
func (c *Client) AllWantToWatch(ctx context.Context) ([]movie.Movie, error) {
	v, err := c.api.User.WantMovies(ctx)
	return projectMovies(v), err
}

// ListRecentMovies returns the account's recent viewing history.
func (c *Client) ListRecentMovies(ctx context.Context) ([]movie.Movie, error) {
	v, err := c.api.User.RecentViewed(ctx)
	return projectMovies(v), err
}

// AllCollected collects saved entities of the requested kind across pages.
func (c *Client) AllCollected(ctx context.Context, kind string) ([]entity.Entity, error) {
	v, err := c.api.User.Collected(ctx, kind)
	return projectEntities(v), err
}
