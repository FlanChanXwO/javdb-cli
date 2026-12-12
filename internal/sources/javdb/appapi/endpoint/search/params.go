package search

import (
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// Zones 保留 endpoint 内部对共享 zone map 的便捷引用。
var Zones = model.Zones

// BuildSearchParams returns query params for /api/v2/search (public params merged by client).
func BuildSearchParams(opt native.SearchQuery) map[string]string {
	if opt.Page <= 0 {
		opt.Page = 1
	}
	p := map[string]string{
		"q":    opt.Keyword,
		"page": strconv.Itoa(opt.Page),
	}
	if opt.Zone != "" && opt.Zone != native.ZoneAll {
		if z, ok := Zones[opt.Zone]; ok {
			p["movie_type"] = strconv.Itoa(z)
		}
	}
	if opt.Sort != "" {
		p["movie_sort_by"] = opt.Sort
	}
	if opt.FilterBy != "" {
		p["movie_filter_by"] = opt.FilterBy
	}
	if opt.Dimension != "" {
		p["type"] = opt.Dimension
	}
	if opt.Limit > 0 {
		p["limit"] = strconv.Itoa(opt.Limit)
	}
	return p
}
