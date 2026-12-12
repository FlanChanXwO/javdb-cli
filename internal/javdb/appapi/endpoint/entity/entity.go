package entity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/search"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	sdkentity "github.com/FlanChanXwO/javdb-cli/sdk/entity"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// defaultMaxPages 是实体作品聚合的默认分页上限。
const defaultMaxPages = 50

// Endpoint 提供实体作品、详情、解析端点。
type Endpoint struct {
	c      *client.Client
	search *search.Endpoint
}

// New 用共享 transport 与搜索端点 构造 entity端点。
func New(c *client.Client, search *search.Endpoint) *Endpoint {
	return &Endpoint{c: c, search: search}
}

// EntityMovies 携带取消信号通过 GET /api/v1/movies/tags 列出实体关联影片。
func (e *Endpoint) EntityMovies(ctx context.Context, kind, entityID string, opt javdbapi.EntityMoviesQuery) (model.PagePayload, error) {
	if opt.Zone == "" {
		opt.Zone = javdbapi.ZoneCensored
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	if opt.Limit <= 0 {
		opt.Limit = javdbapi.DefaultEntityMoviesLimit
	}
	if opt.Sort == "" {
		opt.Sort = javdbapi.SortReleaseDate
	}
	if opt.Order == "" {
		opt.Order = javdbapi.OrderDescending
	}
	mask, err := browse.BuildEntityFilter(kind, entityID, opt.Zone, opt.MainFlags)
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"filter_by":      mask,
		"filter_by_tags": strings.Join(opt.TagIDs, ","),
		"sort_by":        opt.Sort,
		"order_by":       opt.Order,
		"page":           strconv.Itoa(opt.Page),
		"limit":          strconv.Itoa(opt.Limit),
	}
	var data map[string]json.RawMessage
	err = e.c.GetJSONContext(ctx, "/api/v1/movies/tags", params, &data)
	return model.PagePayload(data), err
}

// EntityDetail 携带取消信号拉取 GET /api/v1/{kind}s/{id}（合集为 lists/{id}）。
func (e *Endpoint) EntityDetail(ctx context.Context, kind, id string) (map[string]any, error) {
	var path string
	switch kind {
	case sdkentity.KindActor:
		path = "/api/v1/actors/" + id
	case sdkentity.KindSeries:
		path = "/api/v1/series/" + id
	case sdkentity.KindMaker:
		path = "/api/v1/makers/" + id
	case sdkentity.KindDirector:
		path = "/api/v1/directors/" + id
	case sdkentity.KindCode:
		path = "/api/v1/codes/" + id
	case sdkentity.KindList:
		path = "/api/v1/lists/" + id
	default:
		return nil, fmt.Errorf("unknown entity kind: %s", kind)
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, path, nil, &data); err != nil {
		return nil, err
	}
	var fields jsonx.Object
	if nested := data[kind]; len(nested) > 0 && string(nested) != "null" {
		err := json.Unmarshal(nested, &fields)
		return fields, err
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(raw, &fields)
	return fields, err
}

// ResolveEntity 携带取消信号将实体 ID 或名称解析为实体 ID。
func (e *Endpoint) ResolveEntity(ctx context.Context, kind, ref, zone string) (string, error) {
	if _, ok := browse.EntityLetters[kind]; !ok {
		return "", fmt.Errorf("unknown entity kind: %s", kind)
	}
	if zone == "" {
		zone = javdbapi.ZoneCensored
	}
	// 1) treat as id
	meta, detailErr := e.EntityDetail(ctx, kind, ref)
	if detailErr == nil {
		if id := scalar.String(meta["id"]); id != "" {
			return id, nil
		}
		// some payloads only nest without id field on success of path
		return ref, nil
	}
	var rejected *apierror.AuthRequired
	if errors.As(detailErr, &rejected) {
		return "", detailErr
	}
	if ctx != nil && ctx.Err() != nil {
		return "", ctx.Err()
	}
	// 2) search by name
	res, err := e.search.Search(ctx, javdbapi.SearchQuery{Keyword: ref, Dimension: kind, Zone: zone, Page: 1})
	if err != nil {
		return "", err
	}
	key := SearchDimensionKey(kind)
	items := res.Named(key)
	refCF := strings.ToLower(strings.TrimSpace(ref))
	for _, it := range items {
		name := strings.ToLower(scalar.String(it["name"]))
		if name == "" {
			name = strings.ToLower(scalar.String(it["name_zht"]))
		}
		if name == refCF || strings.ToLower(scalar.String(it["id"])) == refCF {
			return scalar.String(it["id"]), nil
		}
	}
	if len(items) > 0 {
		return scalar.String(items[0]["id"]), nil
	}
	return "", &apierror.Error{Action: "NotFound", Message: fmt.Sprintf("no %s matching %q", kind, ref)}
}

// SearchDimensionKey 将实体类别映射到搜索响应的对象数组键。
func SearchDimensionKey(kind string) string {
	switch kind {
	case sdkentity.KindActor:
		return "actors"
	case sdkentity.KindSeries:
		return "series"
	case sdkentity.KindMaker:
		return "makers"
	case sdkentity.KindDirector:
		return "directors"
	case sdkentity.KindCode:
		return "codes"
	case sdkentity.KindList:
		return "lists"
	default:
		return kind + "s"
	}
}

// AllEntityMovies 携带取消信号分页聚合实体作品列表（受 maxPages 上限约束）。
func AllEntityMovies(e *Endpoint, ctx context.Context, kind, entityID string, opt javdbapi.EntityMoviesQuery, maxPages int) ([]map[string]any, error) {
	if maxPages <= 0 {
		maxPages = defaultMaxPages
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	var all []map[string]any
	seen := map[string]bool{}
	for i := 0; i < maxPages; i++ {
		opt.Page = i + 1
		res, err := e.EntityMovies(ctx, kind, entityID, opt)
		if err != nil {
			return all, err
		}
		page := res.Movies()
		if len(page) == 0 {
			break
		}
		for _, m := range page {
			id := scalar.String(m["id"])
			if id != "" {
				if seen[id] {
					continue
				}
				seen[id] = true
			}
			all = append(all, m)
		}
	}
	return all, nil
}
