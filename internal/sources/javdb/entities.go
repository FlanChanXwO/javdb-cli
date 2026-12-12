package javdb

import (
	"context"

	entityendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// entityClient 通过共享源客户端提供实体解析、详情、搜索与作品查询能力。
type entityClient struct {
	native.EntityService
	client *Client
}

// Entities 返回共享源客户端的 Entities 领域能力。
func (c *Client) Entities() native.EntityService { return entityClient{client: c} }

// Resolve 按源内 ID 或名称解析实体引用。
func (d entityClient) Resolve(ctx context.Context, kind, ref, zone string) (string, error) {
	return entityendpoint.ResolveEntityContext(d.client.api.Entity, ctx, kind, ref, zone)
}

// Get 按源内 ID 读取实体详情。
func (d entityClient) Get(ctx context.Context, kind, id string) (entity.Entity, error) {
	v, err := entityendpoint.EntityDetailContext(d.client.api.Entity, ctx, kind, id)
	return projectEntity(v), err
}

// ListMovies 按指定筛选条件读取一页实体作品。
func (d entityClient) ListMovies(ctx context.Context, kind, id string, opt native.EntityMoviesQuery) (movie.Page, error) {
	v, err := entityendpoint.EntityMoviesContext(d.client.api.Entity, ctx, kind, id, opt)
	return projectMoviePage(v), err
}

// AllMovies 按来源分页规则聚合实体作品。
func (d entityClient) AllMovies(ctx context.Context, kind, id string, opt native.EntityMoviesQuery, maxPages int) ([]movie.Movie, error) {
	v, err := entityendpoint.AllEntityMoviesContext(d.client.api.Entity, ctx, kind, id, opt, maxPages)
	return projectMovies(v), err
}

// Search 获取一页实体搜索结果及完整响应维度。
func (d entityClient) Search(ctx context.Context, r entity.SearchRequest) (entity.Page, error) {
	v, err := d.client.api.Search.SearchContext(ctx, native.SearchQuery{Keyword: r.Keyword, Page: r.Page, Dimension: r.Kind})
	return entity.Page{Items: projectEntities(v.Named(entityendpoint.SearchDimensionKey(r.Kind))), Data: v}, err
}
