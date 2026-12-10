package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/lists"
)

// SimpleList is a user list entry with movie membership status.
type SimpleList struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Privacy     string `json:"privacy,omitempty"`
	IsDefault   bool   `json:"is_default"`
	MoviesCount int    `json:"movies_count"`
	HasMovie    bool   `json:"has_movie"`
}

// MyLists returns the current user's playlists (auth).
func (c *Client) MyLists(ctx context.Context, page, limit int, sortBy string) (SearchResult, error) {
	_ = ctx
	return c.api.MyLists(page, limit, sortBy)
}

// ListInfo returns list meta payload.
func (c *Client) ListInfo(ctx context.Context, listID string) (map[string]any, error) {
	_ = ctx
	return c.api.ListInfo(listID)
}

// RelatedLists returns public lists related to a movie.
func (c *Client) RelatedLists(ctx context.Context, movieID string, page, limit int) (SearchResult, error) {
	_ = ctx
	return c.api.RelatedLists(movieID, page, limit)
}

// SimpleLists returns the current user's lists with membership status for movieID (auth).
func (c *Client) SimpleLists(ctx context.Context, movieID string) ([]SimpleList, error) {
	raw, err := lists.SimpleListsContext(c.api, ctx, movieID)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, nil
	}
	out := make([]SimpleList, len(raw))
	for i, item := range raw {
		out[i] = SimpleList{
			ID:          item.ID,
			Name:        item.Name,
			Privacy:     item.Privacy,
			IsDefault:   item.IsDefault,
			MoviesCount: item.MoviesCount,
			HasMovie:    item.HasMovie,
		}
	}
	return out, nil
}

// AddToList adds movieID to the user's list listID (auth).
func (c *Client) AddToList(ctx context.Context, listID, movieID string) error {
	return lists.AddToListContext(c.api, ctx, listID, movieID)
}

// RemoveFromList removes movieID from the user's list listID (auth).
func (c *Client) RemoveFromList(ctx context.Context, listID, movieID string) error {
	return lists.RemoveFromListContext(c.api, ctx, listID, movieID)
}
