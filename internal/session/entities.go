package session

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Entities 为实体查询注入 session 认证恢复。
func (c *Client) Entities() entityQueries { return entityQueries{c} }

// entityQueries 仅重试被拒绝的实体请求。
type entityQueries struct{ c *Client }

// Resolve 在 session 认证策略下解析实体。
func (a entityQueries) Resolve(ctx context.Context, kind, ref, zone string) (string, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (string, error) { return a.c.Client.Entities().Resolve(ctx, kind, ref, zone) })
}

// Get 在 session 认证策略下获取实体。
func (a entityQueries) Get(ctx context.Context, kind, id string) (entity.Entity, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (entity.Entity, error) { return a.c.Client.Entities().Get(ctx, kind, id) })
}

// ListMovies 在 session 认证策略下读取一页作品。
func (a entityQueries) ListMovies(ctx context.Context, kind, id string, query native.EntityMoviesQuery) (movie.Page, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (movie.Page, error) {
		return a.c.Client.Entities().ListMovies(ctx, kind, id, query)
	})
}

// AllMovies 在 session 认证策略下聚合作品页。
func (a entityQueries) AllMovies(ctx context.Context, kind, id string, query native.EntityMoviesQuery, maxPages int) ([]movie.Movie, error) {
	return call(a.c, ctx, false, func(ctx context.Context) ([]movie.Movie, error) {
		return a.c.Client.Entities().AllMovies(ctx, kind, id, query, maxPages)
	})
}
