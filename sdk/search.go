package javdb

import (
	"context"

	entityendpoint "github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Search preserves all JavDB search dimensions and page metadata.
func (c *Client) Search(ctx context.Context, query javdbapi.SearchQuery) (javdbapi.SearchResult, error) {
	data, err := c.api.Search.Search(ctx, query)
	return javdbapi.SearchResult{Data: data}, err
}

// SearchMovies searches for movies by keyword.
func (c *Client) SearchMovies(ctx context.Context, request movie.SearchRequest) (movie.Page, error) {
	data, err := c.api.Search.Search(ctx, javdbapi.SearchQuery{
		Keyword:   request.Keyword,
		Page:      request.Page,
		Dimension: javdbapi.DimensionMovie,
	})
	return projectMoviePage(data), err
}

// SearchEntities searches the requested entity kind and preserves the full page.
func (c *Client) SearchEntities(ctx context.Context, request entity.SearchRequest) (entity.Page, error) {
	data, err := c.api.Search.Search(ctx, javdbapi.SearchQuery{
		Keyword:   request.Keyword,
		Page:      request.Page,
		Dimension: request.Kind,
	})
	return entity.Page{Items: projectEntities(data.Named(entityendpoint.SearchDimensionKey(request.Kind))), Data: data}, err
}
