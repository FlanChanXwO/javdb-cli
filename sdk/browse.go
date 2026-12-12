package javdb

import (
	"context"

	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Browse retrieves a page of movies by tags, dates and sort order.
func (c *Client) Browse(ctx context.Context, query javdbapi.BrowseQuery) (movie.Page, error) {
	data, err := c.api.Browse.Browse(ctx, query)
	return projectMoviePage(data), err
}
