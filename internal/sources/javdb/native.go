package javdb

import (
	"context"

	browseendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// GetMovie 共享签名 transport，一次请求同时返回原生响应与通用影片。
func (c *Client) GetMovie(ctx context.Context, id string) (native.MovieResponse, error) {
	response, err := c.api.Movie.Detail(ctx, id)
	return native.MovieResponse{Data: response.Data, Raw: response.Raw, Movie: projectMovie(response.Fields)}, err
}

// Search 查询一页 JavDB 搜索结果并保留各原生维度。
func (c *Client) Search(ctx context.Context, query native.SearchQuery) (native.SearchResult, error) {
	data, err := c.api.Search.SearchContext(ctx, query)
	return native.SearchResult{Movies: projectMovies(data.Movies()), Data: data}, err
}

// Browse 按 JavDB 标签、日期和排序规则读取一页影片。
func (c *Client) Browse(ctx context.Context, query native.BrowseQuery) (movie.Page, error) {
	data, err := browseendpoint.BrowseContext(c.api.Browse, ctx, query)
	return projectMoviePage(data), err
}
