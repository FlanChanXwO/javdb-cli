package session

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// ResolveEntity 在 session 认证策略下解析实体。
func (c *Client) ResolveEntity(ctx context.Context, kind, ref, zone string) (string, error) {
	return call(c, ctx, false, func(ctx context.Context) (string, error) { return c.Client.ResolveEntity(ctx, kind, ref, zone) })
}

// GetEntity 在 session 认证策略下获取实体。
func (c *Client) GetEntity(ctx context.Context, kind, id string) (entity.Entity, error) {
	return call(c, ctx, false, func(ctx context.Context) (entity.Entity, error) { return c.Client.GetEntity(ctx, kind, id) })
}

// ListEntityMovies 在 session 认证策略下读取一页作品。
func (c *Client) ListEntityMovies(ctx context.Context, kind, id string, query javdbapi.EntityMoviesQuery) (movie.Page, error) {
	return call(c, ctx, false, func(ctx context.Context) (movie.Page, error) {
		return c.Client.ListEntityMovies(ctx, kind, id, query)
	})
}

// AllEntityMovies 在 session 认证策略下聚合作品页。
func (c *Client) AllEntityMovies(ctx context.Context, kind, id string, query javdbapi.EntityMoviesQuery, maxPages int) ([]movie.Movie, error) {
	return call(c, ctx, false, func(ctx context.Context) ([]movie.Movie, error) {
		return c.Client.AllEntityMovies(ctx, kind, id, query, maxPages)
	})
}
