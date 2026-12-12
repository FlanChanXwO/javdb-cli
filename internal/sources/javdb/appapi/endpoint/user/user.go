package user

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/movie"
	sdklibrary "github.com/FlanChanXwO/javdb-cli/sdk/library"
)

// defaultMaxPages 是账号片单与收藏聚合的默认分页上限。
const defaultMaxPages = 100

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
		maxPages = defaultMaxPages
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
	return jsonx.ObjectArray(data["movies"]), nil
}

// WatchedMoviesContext 携带取消信号拉取全部看过影片。
func WatchedMoviesContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	return AllPages(func(p int) ([]map[string]any, error) {
		return ReviewMoviesPageContext(e, ctx, sdklibrary.StatusWatched, p)
	}, 0)
}

// WantMoviesContext 携带取消信号拉取全部想看影片。
func WantMoviesContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	return AllPages(func(p int) ([]map[string]any, error) {
		return ReviewMoviesPageContext(e, ctx, sdklibrary.StatusWantToWatch, p)
	}, 0)
}

// MarkContext 携带取消信号提交 POST /api/v1/movies/{id}/reviews。
func MarkContext(e *UserEndpoint, ctx context.Context, movieID, status string, score int, content string) (map[string]any, error) {
	if status != sdklibrary.StatusWatched && status != sdklibrary.StatusWantToWatch {
		return nil, fmt.Errorf("status must be watched or want_watch")
	}
	var data map[string]json.RawMessage
	if err := e.c.PostFormJSONOnceContext(ctx, "/api/v1/movies/"+movieID+"/reviews", map[string]string{
		"status":  status,
		"score":   strconv.Itoa(score),
		"content": content,
	}, &data); err != nil {
		return nil, err
	}
	var review jsonx.Object
	if nested := data["review"]; len(nested) > 0 && string(nested) != "null" {
		err := json.Unmarshal(nested, &review)
		return review, err
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(raw, &review)
	return review, err
}

// reviewID 将详情中的正整数评论 ID 转为 DELETE 路径使用的十进制字符串。
func reviewID(rev map[string]any) string {
	if rev == nil {
		return ""
	}
	rawID := rev["id"]
	if number, ok := rawID.(json.Number); ok {
		id, exact := scalar.TruncateJSONNumber(number)
		if !exact || !id.IsInt64() || id.Sign() <= 0 {
			return ""
		}
		return id.String()
	}
	id, ok := scalar.Int64(rawID)
	if !ok || id <= 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

// UnmarkContext 携带取消信号删除用户对指定影片的标记。
func UnmarkContext(e *UserEndpoint, ctx context.Context, movieID string) (bool, error) {
	detail, err := e.movie.Detail(ctx, movieID)
	if err != nil {
		return false, err
	}
	rev, _ := detail.Fields["review"].(map[string]any)
	if rev == nil {
		return false, nil
	}
	rid := reviewID(rev)
	if rid == "" {
		return false, nil
	}
	if err := e.c.DeleteOnceContext(ctx, "/api/v1/movies/"+movieID+"/reviews/"+rid); err != nil {
		return false, err
	}
	return true, nil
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
	return jsonx.ObjectArray(data[spec.Key]), nil
}

// CollectedContext 携带取消信号聚合用户收藏指定分类的全部页面。
func CollectedContext(e *UserEndpoint, ctx context.Context, kind string) ([]map[string]any, error) {
	if _, ok := CollectionSpecs[kind]; !ok {
		return nil, fmt.Errorf("collection kind must be one of actors|series|codes|makers|directors")
	}
	return AllPages(func(p int) ([]map[string]any, error) {
		return CollectedPageContext(e, ctx, kind, p)
	}, 0)
}

// RecentViewedContext 携带取消信号拉取 GET /api/v1/users/recent_viewed 影片列表。
func RecentViewedContext(e *UserEndpoint, ctx context.Context) ([]map[string]any, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/users/recent_viewed", nil, &data); err != nil {
		return nil, err
	}
	return jsonx.ObjectArray(data["movies"]), nil
}
