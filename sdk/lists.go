package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/lists"
)

// SimpleList is a user list entry with movie membership status.
type SimpleList = appapi.SimpleList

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
	return lists.SimpleListsContext(appapi.ListsEndpoint(c.api), ctx, movieID)
}

// AddToList adds movieID to the user's list listID (auth).
func (c *Client) AddToList(ctx context.Context, listID, movieID string) error {
	return lists.AddToListContext(appapi.ListsEndpoint(c.api), ctx, listID, movieID)
}

// RemoveFromList removes movieID from the user's list listID (auth).
func (c *Client) RemoveFromList(ctx context.Context, listID, movieID string) error {
	return lists.RemoveFromListContext(appapi.ListsEndpoint(c.api), ctx, listID, movieID)
}
