package javdb

import (
	"context"

	rankingsendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/rankings"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
	"github.com/FlanChanXwO/javdb-cli/sdk/ranking"
)

// rankingClient 通过共享源客户端提供影片、演员与 TOP250 排行能力。
type rankingClient struct {
	ranking.Service
	client *Client
}

// Rankings 返回共享源客户端的 Rankings 领域能力。
func (c *Client) Rankings() ranking.Service { return rankingClient{client: c} }

// ListMovies 读取指定分区及周期的影片排行。
func (d rankingClient) ListMovies(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := rankingsendpoint.RankingsMoviesContext(d.client.api.Rankings, ctx, zone, period)
	return projectMoviePage(v), err
}

// ListActors 读取指定周期的演员排行。
func (d rankingClient) ListActors(ctx context.Context, period string) (entity.Page, error) {
	v, err := rankingsendpoint.RankingsActorsContext(d.client.api.Rankings, ctx, period)
	return entity.Page{Items: projectEntities(v.Named("actors")), Data: v}, err
}

// ListPlaybackMovies 读取指定分区及周期的播放排行。
func (d rankingClient) ListPlaybackMovies(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := rankingsendpoint.RankingsPlaybackContext(d.client.api.Rankings, ctx, zone, period)
	return projectMoviePage(v), err
}

// Top250 按筛选条件读取一页 TOP250。
func (d rankingClient) Top250(ctx context.Context, r ranking.Top250Request) (movie.Page, error) {
	v, err := rankingsendpoint.Top250Context(d.client.api.Rankings, ctx, r.Zone, r.Year, r.StartRank, r.Page, r.Limit, r.IgnoreWatched)
	return projectMoviePage(v), err
}
