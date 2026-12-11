package session

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Entities 为实体查询注入 session 认证恢复。
func (c *Client) Entities() authenticatedEntities { return authenticatedEntities{c} }

// authenticatedEntities 仅重试被拒绝的实体请求。
type authenticatedEntities struct{ c *Client }

// Resolve 在 session 认证策略下解析实体。
func (a authenticatedEntities) Resolve(ctx context.Context, k, r, z string) (string, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (string, error) { return a.c.Client.Entities().Resolve(ctx, k, r, z) })
}

// Get 在 session 认证策略下获取实体。
func (a authenticatedEntities) Get(ctx context.Context, k, id string) (entity.Entity, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (entity.Entity, error) { return a.c.Client.Entities().Get(ctx, k, id) })
}

// ListMovies 在 session 认证策略下读取一页作品。
func (a authenticatedEntities) ListMovies(ctx context.Context, k, id string, o native.EntityMoviesQuery) (movie.Page, error) {
	return call(a.c, ctx, false, func(ctx context.Context) (movie.Page, error) { return a.c.Client.Entities().ListMovies(ctx, k, id, o) })
}

// AllMovies 在 session 认证策略下聚合作品页。
func (a authenticatedEntities) AllMovies(ctx context.Context, k, id string, o native.EntityMoviesQuery, max int) ([]movie.Movie, error) {
	return call(a.c, ctx, false, func(ctx context.Context) ([]movie.Movie, error) {
		return a.c.Client.Entities().AllMovies(ctx, k, id, o, max)
	})
}
