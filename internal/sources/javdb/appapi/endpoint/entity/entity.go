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
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/search"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	contractapierror "github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// EntityEndpoint 提供实体作品、详情、解析 capability。
type EntityEndpoint struct {
	c      *client.Client
	search *search.SearchEndpoint
}

// NewEntity 用共享 transport 与搜索端点 构造 entity capability。
func NewEntity(c *client.Client, search *search.SearchEndpoint) *EntityEndpoint {
	return &EntityEndpoint{c: c, search: search}
}

// EntityMoviesContext 携带取消信号通过 GET /api/v1/movies/tags 列出实体关联影片。
func EntityMoviesContext(e *EntityEndpoint, ctx context.Context, kind, entityID string, opt native.EntityMoviesQuery) (model.SearchResult, error) {
	if opt.Zone == "" {
		opt.Zone = "censored"
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	if opt.Limit <= 0 {
		opt.Limit = 20
	}
	if opt.Sort == "" {
		opt.Sort = "release"
	}
	if opt.Order == "" {
		opt.Order = "desc"
	}
	mask, err := browse.BuildEntityFilter(kind, entityID, opt.Zone, opt.Main)
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"filter_by":      mask,
		"filter_by_tags": strings.Join(opt.Tags, ","),
		"sort_by":        opt.Sort,
		"order_by":       opt.Order,
		"page":           strconv.Itoa(opt.Page),
		"limit":          strconv.Itoa(opt.Limit),
	}
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/movies/tags", params, &data); err != nil {
		return nil, err
	}
	return model.SearchResult(data), nil
}

// EntityDetailContext 携带取消信号拉取 GET /api/v1/{kind}s/{id}（合集为 lists/{id}）。
func EntityDetailContext(e *EntityEndpoint, ctx context.Context, kind, id string) (map[string]any, error) {
	var path string
	switch kind {
	case "actor":
		path = "/api/v1/actors/" + id
	case "series":
		path = "/api/v1/series/" + id
	case "maker":
		path = "/api/v1/makers/" + id
	case "director":
		path = "/api/v1/directors/" + id
	case "code":
		path = "/api/v1/codes/" + id
	case "list":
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

// ResolveEntityContext 携带取消信号将实体 ID 或名称解析为实体 ID。
func ResolveEntityContext(e *EntityEndpoint, ctx context.Context, kind, ref, zone string) (string, error) {
	if _, ok := browse.EntityLetters[kind]; !ok {
		return "", fmt.Errorf("unknown entity kind: %s", kind)
	}
	if zone == "" {
		zone = "censored"
	}
	// 1) treat as id
	meta, detailErr := EntityDetailContext(e, ctx, kind, ref)
	if detailErr == nil {
		if id := scalar.String(meta["id"]); id != "" {
			return id, nil
		}
		// some payloads only nest without id field on success of path
		return ref, nil
	}
	var rejected *contractapierror.AuthRequired
	if errors.As(detailErr, &rejected) {
		return "", detailErr
	}
	if ctx != nil && ctx.Err() != nil {
		return "", ctx.Err()
	}
	// 2) search by name
	res, err := e.search.SearchContext(ctx, native.SearchQuery{Keyword: ref, Type: kind, Zone: zone, Page: 1})
	if err != nil {
		return "", err
	}
	key := SearchTypeListKey(kind)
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
	return "", &contractapierror.Error{Action: "NotFound", Message: fmt.Sprintf("no %s matching %q", kind, ref)}
}

// SearchTypeListKey maps entity kind to search response list key.
func SearchTypeListKey(kind string) string {
	switch kind {
	case "actor":
		return "actors"
	case "series":
		return "series"
	case "maker":
		return "makers"
	case "director":
		return "directors"
	case "code":
		return "codes"
	case "list":
		return "lists"
	default:
		return kind + "s"
	}
}

// AllEntityMoviesContext 携带取消信号分页聚合实体作品列表（受 maxPages 上限约束）。
func AllEntityMoviesContext(e *EntityEndpoint, ctx context.Context, kind, entityID string, opt native.EntityMoviesQuery, maxPages int) ([]map[string]any, error) {
	if maxPages <= 0 {
		maxPages = 50
	}
	if opt.Page <= 0 {
		opt.Page = 1
	}
	var all []map[string]any
	seen := map[string]bool{}
	for i := 0; i < maxPages; i++ {
		opt.Page = i + 1
		res, err := EntityMoviesContext(e, ctx, kind, entityID, opt)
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
