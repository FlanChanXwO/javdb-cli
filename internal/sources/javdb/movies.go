package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	movieendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/movie"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// movieClient 通过共享源客户端提供影片读取、番号解析、搜索、磁力与评论能力。
type movieClient struct {
	movie.Service
	client *Client
}

// Movies 返回共享源客户端的 Movies 领域能力。
func (c *Client) Movies() movie.Service { return movieClient{client: c} }

// Get 从共享详情响应中提取通用影片。
func (d movieClient) Get(ctx context.Context, id string) (movie.Movie, error) {
	r, err := d.client.GetMovie(ctx, id)
	return r.Movie, err
}

// ResolveNumber 按完整或唯一格式等价匹配解析番号。
func (d movieClient) ResolveNumber(ctx context.Context, n string) (string, error) {
	return movieendpoint.ResolveMovieIDContext(d.client.api.Movie, ctx, n)
}

// ResolveNumberExact 按大小写不敏感的完整匹配解析番号。
func (d movieClient) ResolveNumberExact(ctx context.Context, n string) (string, error) {
	return d.client.api.Movie.ResolveMovieIDExact(ctx, n)
}

// Search 查询一页影片，显式选择 movie 维度。
func (d movieClient) Search(ctx context.Context, r movie.SearchRequest) (movie.Page, error) {
	result, err := d.client.Search(ctx, native.SearchQuery{Keyword: r.Keyword, Page: r.Page, Dimension: native.DimensionMovie})
	return movie.Page{Items: result.Movies, Data: result.Data}, err
}

// ListMagnets 读取影片磁力列表并构造磁力 URI。
func (d movieClient) ListMagnets(ctx context.Context, id string) ([]movie.Magnet, error) {
	v, err := movieendpoint.MovieMagnetsContext(d.client.api.Movie, ctx, id)
	if v == nil {
		return nil, err
	}
	out := make([]movie.Magnet, len(v))
	for i, f := range v {
		out[i] = movie.Magnet{Name: scalar.String(f["name"]), URI: magnetURI(f), Fields: f}
	}
	return out, err
}

// ListReviews 读取一页评论，条数沿用来源默认值。
func (d movieClient) ListReviews(ctx context.Context, id string, r movie.ReviewsRequest) ([]movie.Review, error) {
	return d.client.ListMovieReviews(ctx, id, native.ReviewQuery{Page: r.Page})
}

// ListMovieReviews 获取一页评论，允许指定 JavDB 的 limit。
func (c *Client) ListMovieReviews(ctx context.Context, id string, r native.ReviewQuery) ([]movie.Review, error) {
	v, err := movieendpoint.MovieCommentsContext(c.api.Movie, ctx, id, r.Page, r.Limit)
	if v == nil {
		return nil, err
	}
	out := make([]movie.Review, len(v))
	for i, f := range v {
		out[i] = movie.Review{ID: sourceID(f["id"]), Content: scalar.String(f["content"]), Fields: f}
	}
	return out, err
}
