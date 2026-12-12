package session

import (
	"context"

	display "github.com/FlanChanXwO/javdb-cli/internal/display"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/library"
	sdklist "github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/ranking"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// call 注入单请求认证恢复，并按命令约定提前检查本机账号。
func call[T any](c *Client, ctx context.Context, required bool, fn func(context.Context) (T, error)) (T, error) {
	if required {
		if err := c.requireAccount(); err != nil {
			var zero T
			return zero, err
		}
	}
	return fn(c.requestContext(ctx))
}

// MyLists 读取默认账号的一页片单。
func (c *Client) MyLists(ctx context.Context, page, limit int, sortBy string) (display.QueryResult, error) {
	return call(c, ctx, true, func(ctx context.Context) (display.QueryResult, error) {
		return listPageData(c.Client.Lists().ListMine(ctx, page, limit, sortBy))
	})
}

// ListInfo 读取片单详情并保留展示使用的源字段。
func (c *Client) ListInfo(ctx context.Context, listID string) (map[string]any, error) {
	return call(c, ctx, false, func(ctx context.Context) (map[string]any, error) {
		return listFields(c.Client.Lists().Get(ctx, listID))
	})
}

// RelatedLists 读取和指定影片相关的一页片单。
func (c *Client) RelatedLists(ctx context.Context, movieID string, page, limit int) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		return listPageData(c.Client.Lists().ListRelated(ctx, movieID, page, limit))
	})
}

// SimpleLists 读取默认账号对指定影片的片单归属。
func (c *Client) SimpleLists(ctx context.Context, movieID string) ([]sdklist.Membership, error) {
	return call(c, ctx, true, func(ctx context.Context) ([]sdklist.Membership, error) {
		return c.Client.Lists().ListMemberships(ctx, movieID)
	})
}

// AddToList 将指定影片加入默认账号的片单。
func (c *Client) AddToList(ctx context.Context, listID, movieID string) error {
	if err := c.requireAccount(); err != nil {
		return err
	}
	return c.Client.Lists().AddMovie(c.requestContext(ctx), listID, movieID)
}

// RemoveFromList 将指定影片移出默认账号的片单。
func (c *Client) RemoveFromList(ctx context.Context, listID, movieID string) error {
	if err := c.requireAccount(); err != nil {
		return err
	}
	return c.Client.Lists().RemoveMovie(c.requestContext(ctx), listID, movieID)
}

// WatchedMovies 聚合默认账号看过的影片。
func (c *Client) WatchedMovies(ctx context.Context) ([]map[string]any, error) {
	return call(c, ctx, true, func(ctx context.Context) ([]map[string]any, error) {
		return movieMaps(c.Client.Library().AllWatched(ctx))
	})
}

// WantMovies 聚合默认账号想看的影片。
func (c *Client) WantMovies(ctx context.Context) ([]map[string]any, error) {
	return call(c, ctx, true, func(ctx context.Context) ([]map[string]any, error) {
		return movieMaps(c.Client.Library().AllWantToWatch(ctx))
	})
}

// Mark 一次提交观看状态、评分和评论。
func (c *Client) Mark(ctx context.Context, movieID, status string, score int, content string) (map[string]any, error) {
	return call(c, ctx, true, func(ctx context.Context) (map[string]any, error) {
		return reviewFields(c.Client.Library().UpdateEntry(ctx, movieID, library.UpdateRequest{Status: status, Score: score, Content: content}))
	})
}

// Unmark 移除默认账号对指定影片的标记。
func (c *Client) Unmark(ctx context.Context, movieID string) (bool, error) {
	return call(c, ctx, true, func(ctx context.Context) (bool, error) { return c.Client.Library().RemoveEntry(ctx, movieID) })
}

// Collected 聚合默认账号收藏的指定类别实体。
func (c *Client) Collected(ctx context.Context, kind string) ([]map[string]any, error) {
	return call(c, ctx, true, func(ctx context.Context) ([]map[string]any, error) {
		return entityMaps(c.Client.Library().AllCollected(ctx, kind))
	})
}

// RecentViewed 读取默认账号的近期浏览记录。
func (c *Client) RecentViewed(ctx context.Context) ([]map[string]any, error) {
	return call(c, ctx, true, func(ctx context.Context) ([]map[string]any, error) {
		return movieMaps(c.Client.Library().ListRecent(ctx))
	})
}

// LoadOrRefreshTaxonomy 读取本地目录或显式刷新。
func (c *Client) LoadOrRefreshTaxonomy(ctx context.Context, zone string, force bool) (*tag.Taxonomy, string, error) {
	return c.loadTaxonomy(c.requestContext(ctx), zone, force)
}

// ResolveTags 用当前分区的目录解析标签引用。
func (c *Client) ResolveTags(ctx context.Context, refs []string, zone string) ([]string, error) {
	return call(c, ctx, false, func(ctx context.Context) ([]string, error) { return c.resolveTags(ctx, refs, zone) })
}

// Browse 执行一页带来源筛选条件的浏览查询。
func (c *Client) Browse(ctx context.Context, query native.BrowseQuery) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		return moviePageData(c.Client.JavDB().Browse(ctx, query))
	})
}

// ResolveMovieIDExact 按完整相等的番号解析影片 ID。
func (c *Client) ResolveMovieIDExact(ctx context.Context, number string) (string, error) {
	return call(c, ctx, false, func(ctx context.Context) (string, error) { return c.Client.Movies().ResolveNumberExact(ctx, number) })
}

// RankingsMovies 读取指定分区和周期的影片排行。
func (c *Client) RankingsMovies(ctx context.Context, zone, period string) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		return moviePageData(c.Client.Rankings().ListMovies(ctx, zone, period))
	})
}

// RankingsActors 读取指定周期的演员排行。
func (c *Client) RankingsActors(ctx context.Context, period string) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		return entityPageData(c.Client.Rankings().ListActors(ctx, period))
	})
}

// RankingsPlayback 读取指定分区和周期的播放排行。
func (c *Client) RankingsPlayback(ctx context.Context, zone, period string) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		return moviePageData(c.Client.Rankings().ListPlaybackMovies(ctx, zone, period))
	})
}

// Top250 按来源筛选条件读取一页 TOP250。
func (c *Client) Top250(ctx context.Context, zone, year string, startRank, page, limit int, ignoreWatched bool) (display.QueryResult, error) {
	return call(c, ctx, true, func(ctx context.Context) (display.QueryResult, error) {
		return moviePageData(c.Client.Rankings().Top250(ctx, ranking.Top250Request{Zone: zone, Year: year, StartRank: startRank, Page: page, Limit: limit, IgnoreWatched: ignoreWatched}))
	})
}

// Search 执行一页 JavDB 搜索并保留原始响应维度。
func (c *Client) Search(ctx context.Context, query native.SearchQuery) (display.QueryResult, error) {
	return call(c, ctx, false, func(ctx context.Context) (display.QueryResult, error) {
		result, err := c.Client.JavDB().Search(ctx, query)
		return display.QueryResult(result.Data), err
	})
}

// MovieDetail 读取影片详情并投影为 CLI 使用的完整源字段。
func (c *Client) MovieDetail(ctx context.Context, movieID string) (map[string]any, error) {
	return call(c, ctx, false, func(ctx context.Context) (map[string]any, error) {
		return movieFields(c.Client.Movies().Get(ctx, movieID))
	})
}

// MovieMagnets 读取影片磁力并保留筛选使用的字段。
func (c *Client) MovieMagnets(ctx context.Context, movieID string) ([]map[string]any, error) {
	return call(c, ctx, false, func(ctx context.Context) ([]map[string]any, error) {
		return magnetMaps(c.Client.Movies().ListMagnets(ctx, movieID))
	})
}

// MovieComments 读取影片评论的指定页和条数。
func (c *Client) MovieComments(ctx context.Context, movieID string, page, limit int) ([]map[string]any, error) {
	return call(c, ctx, false, func(ctx context.Context) ([]map[string]any, error) {
		return reviewMaps(c.Client.JavDB().ListMovieReviews(ctx, movieID, native.ReviewQuery{Page: page, Limit: limit}))
	})
}

// ResolveMovieID 按完整或唯一格式等价匹配解析影片 ID。
func (c *Client) ResolveMovieID(ctx context.Context, number string) (string, error) {
	return call(c, ctx, false, func(ctx context.Context) (string, error) { return c.Client.Movies().ResolveNumber(ctx, number) })
}
