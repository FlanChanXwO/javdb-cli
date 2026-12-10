package user

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/codec"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/movie"
)

// CollectionSpecs maps collection kind → (path, response list key).
// collected_lists is intentionally omitted (server 500).
var CollectionSpecs = map[string]struct {
	Path string
	Key  string
}{
	"actors":    {"/api/v1/users/collected_actors", "actors"},
	"series":    {"/api/v1/users/collected_series", "series"},
	"codes":     {"/api/v1/users/collected_codes", "codes"},
	"makers":    {"/api/v1/users/collected_makers", "makers"},
	"directors": {"/api/v1/users/collected_directors", "directors"},
}

// UserEndpoint 提供用户 review、标记与收藏 capability。
type UserEndpoint struct {
	c     *client.Client
	movie *movie.MovieEndpoint
}

// NewUser 用共享 transport 与 movie capability 构造 user capability。
func NewUser(c *client.Client, movie *movie.MovieEndpoint) *UserEndpoint {
	return &UserEndpoint{c: c, movie: movie}
}

// AllPages aggregates pages until empty, de-duplicating by id.
func AllPages(fetch func(page int) ([]map[string]any, error), maxPages int) ([]map[string]any, error) {
	if maxPages <= 0 {
		maxPages = 100
	}
	var out []map[string]any
	seen := map[string]bool{}
	for page := 1; page <= maxPages; page++ {
		items, err := fetch(page)
		if err != nil {
			return out, err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			id := scalar.String(it["id"])
			if id != "" {
				if seen[id] {
					continue
				}
				seen[id] = true
			}
			out = append(out, it)
		}
	}
	return out, nil
}

// ReviewMoviesPage is one page of GET /api/v2/users/review_movies.
func (e *UserEndpoint) ReviewMoviesPage(status string, page int) ([]map[string]any, error) {
	return ReviewMoviesPageContext(e, context.Background(), status, page)
}

// ReviewMoviesPageContext 携带取消信号请求 GET /api/v2/users/review_movies 单页。
func ReviewMoviesPageContext(e *UserEndpoint, ctx context.Context, status string, page int) ([]map[string]any, error) {
	if page <= 0 {
		page = 1
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v2/users/review_movies", map[string]string{
		"status": status,
		"page":   strconv.Itoa(page),
	}, &data); err != nil {
		return nil, err
	}
	return codec.ObjectArray(data["movies"]), nil
}

// WatchedMovies returns all watched (看過) movies.
func (e *UserEndpoint) WatchedMovies() ([]map[string]any, error) {
	return WatchedMoviesContext(e, context.Background())
}

// WatchedMoviesContext 携带取消信号拉取全部看过影片。
func WatchedMoviesContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	return AllPages(func(p int) ([]map[string]any, error) {
		return ReviewMoviesPageContext(e, ctx, "watched", p)
	}, 100)
}

// WantMovies returns all want_watch (想看) movies.
func (e *UserEndpoint) WantMovies() ([]map[string]any, error) {
	return WantMoviesContext(e, context.Background())
}

// WantMoviesContext 携带取消信号拉取全部想看影片。
func WantMoviesContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	return AllPages(func(p int) ([]map[string]any, error) {
		return ReviewMoviesPageContext(e, ctx, "want_watch", p)
	}, 100)
}

// Mark posts POST /api/v1/movies/{id}/reviews. status ∈ watched|want_watch.
func (e *UserEndpoint) Mark(movieID, status string, score int, content string) (map[string]any, error) {
	return MarkContext(e, context.Background(), movieID, status, score, content)
}

// MarkContext 携带取消信号提交 POST /api/v1/movies/{id}/reviews。
func MarkContext(e *UserEndpoint, ctx context.Context, movieID, status string, score int, content string) (map[string]any, error) {
	if status != "watched" && status != "want_watch" {
		return nil, fmt.Errorf("status must be watched or want_watch")
	}
	var data map[string]json.RawMessage
	if err := e.c.PostFormJSONContext(ctx, "/api/v1/movies/"+movieID+"/reviews", map[string]string{
		"status":  status,
		"score":   strconv.Itoa(score),
		"content": content,
	}, &data); err != nil {
		return nil, err
	}
	if raw, ok := data["review"]; ok && len(raw) > 0 && string(raw) != "null" {
		var rev map[string]any
		if err := json.Unmarshal(raw, &rev); err == nil {
			return rev, nil
		}
	}
	out := map[string]any{}
	for k, v := range data {
		var x any
		_ = json.Unmarshal(v, &x)
		out[k] = x
	}
	return out, nil
}

// reviewID 把 detail 响应里的 review id 格式化为十进制字符串。review id 是大整数，经
// map[string]any 解码后是 float64，若用 fmt.Sprint 会输出科学计数法（如 2.44850177e+08），
// 导致 DELETE 打到不存在的 review 而被服务端拒绝；这里经 scalar.Int64 取整后再格式化。
func reviewID(rev map[string]any) string {
	if rev == nil {
		return ""
	}
	id, ok := scalar.Int64(rev["id"])
	if !ok || id <= 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

// Unmark deletes the user's review for a movie. Returns false if none.
func (e *UserEndpoint) Unmark(movieID string) (bool, error) {
	return UnmarkContext(e, context.Background(), movieID)
}

// UnmarkContext 携带取消信号删除用户对指定影片的标记。
func UnmarkContext(e *UserEndpoint, ctx context.Context, movieID string) (bool, error) {
	detail, err := e.movie.MovieDetailContext(ctx, movieID)
	if err != nil {
		return false, err
	}
	rev, _ := detail["review"].(map[string]any)
	if rev == nil {
		// review may be nested raw
		if raw, ok := detail["review"]; ok && raw != nil {
			b, _ := json.Marshal(raw)
			_ = json.Unmarshal(b, &rev)
		}
	}
	if rev == nil {
		return false, nil
	}
	rid := reviewID(rev)
	if rid == "" {
		return false, nil
	}
	if err := e.c.DeleteJSONContext(ctx, "/api/v1/movies/"+movieID+"/reviews/"+rid, nil, nil); err != nil {
		return false, err
	}
	return true, nil
}

// CollectedPage is one page of a user collection kind.
func (e *UserEndpoint) CollectedPage(kind string, page int) ([]map[string]any, error) {
	return CollectedPageContext(e, context.Background(), kind, page)
}

// CollectedPageContext 携带取消信号拉取用户收藏指定分类的单页数据。
func CollectedPageContext(e *UserEndpoint, ctx context.Context, kind string, page int) ([]map[string]any, error) {
	spec, ok := CollectionSpecs[kind]
	if !ok {
		return nil, fmt.Errorf("collection kind must be one of actors|series|codes|makers|directors")
	}
	if page <= 0 {
		page = 1
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, spec.Path, map[string]string{"page": strconv.Itoa(page)}, &data); err != nil {
		return nil, err
	}
	return codec.ObjectArray(data[spec.Key]), nil
}

// Collected aggregates all pages of a collection kind.
func (e *UserEndpoint) Collected(kind string) ([]map[string]any, error) {
	return CollectedContext(e, context.Background(), kind)
}

// CollectedContext 携带取消信号聚合用户收藏指定分类的全部页面。
func CollectedContext(e *UserEndpoint, ctx context.Context, kind string) ([]map[string]any, error) {
	if _, ok := CollectionSpecs[kind]; !ok {
		return nil, fmt.Errorf("collection kind must be one of actors|series|codes|makers|directors")
	}
	return AllPages(func(p int) ([]map[string]any, error) {
		return CollectedPageContext(e, ctx, kind, p)
	}, 100)
}

// RecentViewed returns GET /api/v1/users/recent_viewed movies (unpaged).
func (e *UserEndpoint) RecentViewed() ([]map[string]any, error) {
	return RecentViewedContext(e, context.Background())
}

// RecentViewedContext 携带取消信号拉取 GET /api/v1/users/recent_viewed 影片列表。
func RecentViewedContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/users/recent_viewed", nil, &data); err != nil {
		return nil, err
	}
	return codec.ObjectArray(data["movies"]), nil
}
