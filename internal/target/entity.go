// Package target 只保留六类实体命令共享的查询用例。
//
// Execute 统一实体解析、tag 解析、单页/全部页查询、影片过滤与实体 metadata 行为；
// 不创建 Cobra command、不写输出、不编码 JSON。命名实体投影位于 internal/display。
package target

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/display"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Options 是实体查询的 flag 投影。
type Options struct {
	Zone       string
	Sort       string
	Order      string
	Page       int
	Limit      int
	TagRefs    []string
	Main       []string
	AllPages   bool
	HasMagnets bool
}

// Result 是实体查询结果。
type Result struct {
	Entity   map[string]any
	EntityID string
	Movies   []map[string]any
}

// entityQueries 提供实体命令使用的元数据、解析与作品查询。
type entityQueries interface {
	GetEntity(context.Context, string, string) (entity.Entity, error)
	ResolveEntity(context.Context, string, string, string) (string, error)
	ListEntityMovies(context.Context, string, string, javdbapi.EntityMoviesQuery) (movie.Page, error)
	AllEntityMovies(context.Context, string, string, javdbapi.EntityMoviesQuery, int) ([]movie.Movie, error)
}

// Execute 执行一个实体命令的查询用例。kind 是 actor/series/maker/director/code/list。
func Execute(ctx context.Context, entities entityQueries, resolveTags func(context.Context, []string, string) ([]string, error), kind, ref string, options Options) (Result, error) {
	eid, err := entities.ResolveEntity(ctx, kind, ref, options.Zone)
	if err != nil {
		return Result{}, err
	}
	var tagIDs []string
	if len(options.TagRefs) > 0 {
		tagIDs, err = resolveTags(ctx, options.TagRefs, options.Zone)
		if err != nil {
			return Result{}, err
		}
	}
	opt := javdbapi.EntityMoviesQuery{
		Zone: options.Zone, Page: options.Page, Limit: options.Limit,
		Sort: options.Sort, Order: options.Order, MainFlags: options.Main, TagIDs: tagIDs,
	}
	var movies []map[string]any
	if options.AllPages {
		items, fetchErr := entities.AllEntityMovies(ctx, kind, eid, opt, 0)
		if fetchErr != nil {
			return Result{}, fetchErr
		}
		movies = display.MovieFields(items)
	} else {
		res, err := entities.ListEntityMovies(ctx, kind, eid, opt)
		if err != nil {
			return Result{}, err
		}
		movies = display.MovieFields(res.Items)
	}
	if options.HasMagnets {
		movies = display.FilterMoviesWithMagnets(movies)
	}
	var meta map[string]any
	if m, err := entities.GetEntity(ctx, kind, eid); err == nil {
		meta = m.Fields
	} else {
		meta = map[string]any{"id": eid}
	}
	return Result{Entity: meta, EntityID: eid, Movies: movies}, nil
}
