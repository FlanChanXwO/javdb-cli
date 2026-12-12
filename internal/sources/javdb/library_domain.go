package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	userendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/user"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/library"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// libraryDomain 通过共享源客户端提供账号观看状态、评论与收藏能力。
type libraryDomain struct {
	library.Service
	c *Client
}

// Library 返回共享源客户端的 Library 领域能力。
func (c *Client) Library() library.Service { return libraryDomain{c: c} }

// UpdateEntry 合并提交影片观看状态、评分和评论。
func (d libraryDomain) UpdateEntry(ctx context.Context, id string, r library.UpdateRequest) (movie.Review, error) {
	v, err := userendpoint.MarkContext(d.c.api.User, ctx, id, r.Status, r.Score, r.Content)
	return movie.Review{ID: sourceID(v["id"]), Content: scalar.String(v["content"]), Fields: v}, err
}

// RemoveEntry 删除当前账号对影片的标记。
func (d libraryDomain) RemoveEntry(ctx context.Context, id string) (bool, error) {
	return userendpoint.UnmarkContext(d.c.api.User, ctx, id)
}

// AllWatched 聚合当前账号的已看片单。
func (d libraryDomain) AllWatched(ctx context.Context) ([]movie.Movie, error) {
	v, err := userendpoint.WatchedMoviesContext(d.c.api.User, ctx)
	return projectMovies(v), err
}

// AllWanted 聚合当前账号的想看片单。
func (d libraryDomain) AllWanted(ctx context.Context) ([]movie.Movie, error) {
	v, err := userendpoint.WantMoviesContext(d.c.api.User, ctx)
	return projectMovies(v), err
}

// AllRecent 读取当前账号的近期浏览记录。
func (d libraryDomain) AllRecent(ctx context.Context) ([]movie.Movie, error) {
	v, err := userendpoint.RecentViewedContext(d.c.api.User, ctx)
	return projectMovies(v), err
}

// AllCollected 聚合当前账号收藏的指定类别实体。
func (d libraryDomain) AllCollected(ctx context.Context, kind string) ([]entity.Entity, error) {
	v, err := userendpoint.CollectedContext(d.c.api.User, ctx, kind)
	return projectEntities(v), err
}
