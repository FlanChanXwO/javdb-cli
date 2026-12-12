package browse

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	contracttag "github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// BrowseEndpoint 提供 tag 分类浏览、taxonomy 与 tag 解析 capability。
type BrowseEndpoint struct {
	c *client.Client
}

// NewBrowse 用共享 transport 构造 browse capability。
func NewBrowse(c *client.Client) *BrowseEndpoint {
	return &BrowseEndpoint{c: c}
}

// TagsRawContext 携带取消信号拉取 GET /api/v2/tags?type={zone digit} 分类列表。
func TagsRawContext(e *BrowseEndpoint, ctx context.Context, zone, lang string) ([]map[string]any, error) {
	z, ok := model.Zones[zone]
	if !ok {
		return nil, fmt.Errorf("invalid zone %s", zone)
	}
	var data map[string]json.RawMessage
	if err := client.GetJSONLanguageContext(e.c, ctx, "/api/v2/tags", map[string]string{"type": strconv.Itoa(z)}, lang, &data); err != nil {
		return nil, err
	}
	return jsonx.ObjectArray(data["tags"]), nil
}

// FetchTaxonomyContext 获取双语目录，磁盘缓存由调用方管理。
func FetchTaxonomyContext(e *BrowseEndpoint, ctx context.Context, zone string) (*contracttag.Doc, error) {
	z, ok := model.Zones[zone]
	if !ok {
		return nil, fmt.Errorf("invalid zone %s", zone)
	}
	enCats, err := TagsRawContext(e, ctx, zone, "en")
	if err != nil {
		return nil, err
	}
	zhCats, err := TagsRawContext(e, ctx, zone, "zh-TW")
	zhByID := map[string]string{}
	zhCatNames := map[string]string{}
	for _, cat := range zhCats {
		cid := scalar.String(cat["category_id"])
		zhCatNames[cid] = scalar.String(cat["category"])
		for _, t := range jsonx.ObjectSlice(cat["tags"]) {
			tid := scalar.String(t["id"])
			if tid != "" {
				zhByID[tid] = scalar.String(t["name"])
			}
		}
	}
	doc := &contracttag.Doc{Zone: zone, Type: z}
	for _, cat := range enCats {
		cid := scalar.String(cat["category_id"])
		var tagsOut []contracttag.Tag
		for _, t := range jsonx.ObjectSlice(cat["tags"]) {
			tid := scalar.String(t["id"])
			if tid == "" {
				continue
			}
			tagsOut = append(tagsOut, contracttag.Tag{
				ID: tid, NameEN: scalar.String(t["name"]), NameZH: zhByID[tid],
			})
		}
		doc.Categories = append(doc.Categories, contracttag.Category{
			ID: cid, NameEN: scalar.String(cat["category"]), NameZH: zhCatNames[cid], Tags: tagsOut,
		})
	}
	return doc, err
}

// BrowseContext 携带取消信号按标签筛选掩码浏览影片列表。
func BrowseContext(e *BrowseEndpoint, ctx context.Context, opt native.BrowseQuery) (model.SearchResult, error) {
	if opt.Zone == "" {
		opt.Zone = native.ZoneCensored
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	if opt.Limit <= 0 {
		opt.Limit = native.DefaultBrowseLimit
	}
	if opt.Sort == "" {
		opt.Sort = native.SortHit
	}
	if opt.Order == "" {
		opt.Order = native.OrderDescending
	}
	mask, err := BuildTagFilter(opt.Zone, opt.Main, opt.TagIDs, opt.Year, opt.Month)
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"filter_by": mask,
		"sort_by":   opt.Sort,
		"order_by":  opt.Order,
		"page":      strconv.Itoa(opt.Page),
		"limit":     strconv.Itoa(opt.Limit),
	}
	var data map[string]json.RawMessage
	err = e.c.GetJSONContext(ctx, "/api/v1/movies/tags", params, &data)
	return model.SearchResult(data), err
}
