package browse

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// Endpoint 提供 tag 分类浏览、taxonomy 与 tag 解析端点。
type Endpoint struct {
	c *client.Client
}

// New 用共享 transport 构造 browse端点。
func New(c *client.Client) *Endpoint {
	return &Endpoint{c: c}
}

// TagsRaw 携带取消信号拉取 GET /api/v2/tags?type={zone digit} 分类列表。
func (e *Endpoint) TagsRaw(ctx context.Context, zone, lang string) ([]map[string]any, error) {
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

// FetchTaxonomy 获取双语目录，磁盘缓存由调用方管理。
func (e *Endpoint) FetchTaxonomy(ctx context.Context, zone string) (*tag.Taxonomy, error) {
	z, ok := model.Zones[zone]
	if !ok {
		return nil, fmt.Errorf("invalid zone %s", zone)
	}
	enCats, err := e.TagsRaw(ctx, zone, "en")
	if err != nil {
		return nil, err
	}
	zhCats, err := e.TagsRaw(ctx, zone, "zh-TW")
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
	doc := &tag.Taxonomy{Zone: zone, ZoneCode: z}
	for _, cat := range enCats {
		cid := scalar.String(cat["category_id"])
		var tagsOut []tag.Tag
		for _, t := range jsonx.ObjectSlice(cat["tags"]) {
			tid := scalar.String(t["id"])
			if tid == "" {
				continue
			}
			tagsOut = append(tagsOut, tag.Tag{
				ID: tid, NameEN: scalar.String(t["name"]), NameZH: zhByID[tid],
			})
		}
		doc.Categories = append(doc.Categories, tag.Category{
			ID: cid, NameEN: scalar.String(cat["category"]), NameZH: zhCatNames[cid], Tags: tagsOut,
		})
	}
	return doc, err
}

// Browse 携带取消信号按标签筛选掩码浏览影片列表。
func (e *Endpoint) Browse(ctx context.Context, opt javdbapi.BrowseQuery) (model.PagePayload, error) {
	if opt.Zone == "" {
		opt.Zone = javdbapi.ZoneCensored
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	if opt.Limit <= 0 {
		opt.Limit = javdbapi.DefaultBrowseLimit
	}
	if opt.Sort == "" {
		opt.Sort = javdbapi.SortPopularity
	}
	if opt.Order == "" {
		opt.Order = javdbapi.OrderDescending
	}
	mask, err := BuildTagFilter(opt.Zone, opt.MainFlags, opt.TagIDs, opt.Year, opt.Month)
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
	return model.PagePayload(data), err
}
