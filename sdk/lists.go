package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/list"
)

// ListMovieMemberships returns the account's lists and their membership status for a movie.
func (c *Client) ListMovieMemberships(ctx context.Context, id string) ([]list.Membership, error) {
	return c.api.Lists.SimpleLists(ctx, id)
}

// AddMovieToList adds a movie to a list in a single submission.
func (c *Client) AddMovieToList(ctx context.Context, id, movieID string) error {
	return c.api.Lists.AddToList(ctx, id, movieID)
}

// RemoveMovieFromList removes a movie from a list in a single submission.
func (c *Client) RemoveMovieFromList(ctx context.Context, id, movieID string) error {
	return c.api.Lists.RemoveFromList(ctx, id, movieID)
}

// ListMyLists retrieves one page of the current account's lists.
func (c *Client) ListMyLists(ctx context.Context, page, limit int, sort string) (list.Page, error) {
	v, err := c.api.Lists.MyLists(ctx, page, limit, sort)
	return projectListPage(v), err
}

// ListRelatedLists finds lists related to a movie.
func (c *Client) ListRelatedLists(ctx context.Context, id string, page, limit int) (list.Page, error) {
	v, err := c.api.Lists.RelatedLists(ctx, id, page, limit)
	return projectListPage(v), err
}

// GetList retrieves list details and membership information.
func (c *Client) GetList(ctx context.Context, id string) (list.List, error) {
	v, err := c.api.Lists.ListInfo(ctx, id)
	return projectList(v), err
}
