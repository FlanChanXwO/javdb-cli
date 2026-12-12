package javdb

import (
	"context"

	entityendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// entitiesDomain 通过共享源客户端提供实体解析、详情、搜索与作品查询能力。
type entitiesDomain struct {
	native.Entities
	c *Client
}

// Entities 返回共享源客户端的 Entities 领域能力。
func (c *Client) Entities() native.Entities { return entitiesDomain{c: c} }

// Resolve 按源内 ID 或名称解析实体引用。
func (d entitiesDomain) Resolve(ctx context.Context, kind, ref, zone string) (string, error) {
	return entityendpoint.ResolveEntityContext(d.c.api.Entity, ctx, kind, ref, zone)
}

// Get 按源内 ID 读取实体详情。
func (d entitiesDomain) Get(ctx context.Context, kind, id string) (entity.Entity, error) {
	v, err := entityendpoint.EntityDetailContext(d.c.api.Entity, ctx, kind, id)
	return projectEntity(v), err
}

// ListMovies 按指定筛选条件读取一页实体作品。
func (d entitiesDomain) ListMovies(ctx context.Context, kind, id string, opt native.EntityMoviesQuery) (movie.Page, error) {
	v, err := entityendpoint.EntityMoviesContext(d.c.api.Entity, ctx, kind, id, opt)
	return projectPage(v), err
}

// AllMovies 按来源分页规则聚合实体作品。
func (d entitiesDomain) AllMovies(ctx context.Context, kind, id string, opt native.EntityMoviesQuery, maxPages int) ([]movie.Movie, error) {
	v, err := entityendpoint.AllEntityMoviesContext(d.c.api.Entity, ctx, kind, id, opt, maxPages)
	return projectMovies(v), err
}

// Search 获取一页实体搜索结果及完整响应维度。
func (d entitiesDomain) Search(ctx context.Context, r entity.SearchRequest) (entity.Page, error) {
	v, err := d.c.api.Search.SearchContext(ctx, native.SearchQuery{Keyword: r.Keyword, Page: r.Page, Type: r.Kind})
	return entity.Page{Items: projectEntities(v.Named(entityendpoint.SearchTypeListKey(r.Kind))), Data: v}, err
}
