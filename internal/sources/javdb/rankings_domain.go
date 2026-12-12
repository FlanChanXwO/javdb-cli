package javdb

import (
	"context"

	rankingsendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/rankings"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
	"github.com/FlanChanXwO/javdb-cli/sdk/ranking"
)

// rankingsDomain 通过共享源客户端提供影片、演员与 TOP250 排行能力。
type rankingsDomain struct {
	ranking.Service
	c *Client
}

// Rankings 返回共享源客户端的 Rankings 领域能力。
func (c *Client) Rankings() ranking.Service { return rankingsDomain{c: c} }

// Movies 读取指定分区及周期的影片排行。
func (d rankingsDomain) Movies(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := rankingsendpoint.RankingsMoviesContext(d.c.api.Rankings, ctx, zone, period)
	return projectPage(v), err
}

// Actors 读取指定周期的演员排行。
func (d rankingsDomain) Actors(ctx context.Context, period string) (entity.Page, error) {
	v, err := rankingsendpoint.RankingsActorsContext(d.c.api.Rankings, ctx, period)
	return entity.Page{Items: projectEntities(v.Named("actors")), Data: v}, err
}

// Playback 读取指定分区及周期的播放排行。
func (d rankingsDomain) Playback(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := rankingsendpoint.RankingsPlaybackContext(d.c.api.Rankings, ctx, zone, period)
	return projectPage(v), err
}

// Top250 按筛选条件读取一页 TOP250。
func (d rankingsDomain) Top250(ctx context.Context, r ranking.TopRequest) (movie.Page, error) {
	v, err := rankingsendpoint.Top250Context(d.c.api.Rankings, ctx, r.Zone, r.Year, r.StartRank, r.Page, r.Limit, r.IgnoreWatched)
	return projectPage(v), err
}
