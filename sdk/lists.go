package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/lists"
)

// MyLists returns the current user's playlists (auth).
func (c *Client) MyLists(ctx context.Context, page, limit int, sortBy string) (SearchResult, error) {
	return lists.MyListsContext(appapi.GetCapabilities(c.api).Lists, ctx, page, limit, sortBy)
}

// ListInfo returns list meta payload.
func (c *Client) ListInfo(ctx context.Context, listID string) (map[string]any, error) {
	return lists.ListInfoContext(appapi.GetCapabilities(c.api).Lists, ctx, listID)
}

// RelatedLists returns public lists related to a movie.
func (c *Client) RelatedLists(ctx context.Context, movieID string, page, limit int) (SearchResult, error) {
	return lists.RelatedListsContext(appapi.GetCapabilities(c.api).Lists, ctx, movieID, page, limit)
}
