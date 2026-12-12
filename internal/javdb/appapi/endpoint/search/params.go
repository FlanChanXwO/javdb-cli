package search

import (
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// buildSearchParams 将搜索条件转换为 App API 查询参数。
func buildSearchParams(query javdbapi.SearchQuery) map[string]string {
	if query.Page <= 0 {
		query.Page = 1
	}
	params := map[string]string{
		"q":    query.Keyword,
		"page": strconv.Itoa(query.Page),
	}
	if zone, ok := model.Zones[query.Zone]; ok {
		params["movie_type"] = strconv.Itoa(zone)
	}
	if query.Sort != "" {
		params["movie_sort_by"] = query.Sort
	}
	if query.FilterBy != "" {
		params["movie_filter_by"] = query.FilterBy
	}
	if query.Dimension != "" {
		params["type"] = query.Dimension
	}
	if query.Limit > 0 {
		params["limit"] = strconv.Itoa(query.Limit)
	}
	return params
}
