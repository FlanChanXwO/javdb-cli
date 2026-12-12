package rankings

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// Endpoint 提供排行与 TOP250端点。
type Endpoint struct {
	c *client.Client
}

// New 用共享 transport 构造 rankings端点。
func New(c *client.Client) *Endpoint {
	return &Endpoint{c: c}
}

// RankingPeriod maps CLI day/week/month → API daily/weekly/monthly for rankings.
func RankingPeriod(period string) string {
	switch period {
	case javdbapi.RankingPeriodDaily:
		return "daily"
	case javdbapi.RankingPeriodWeekly:
		return "weekly"
	case javdbapi.RankingPeriodMonthly:
		return "monthly"
	default:
		return period
	}
}

func normalizeZone(zone string) string {
	if z, ok := model.Zones[zone]; ok {
		return strconv.Itoa(z)
	}
	return zone
}

// BuildTop250Params builds query for GET /api/v1/movies/top.
// year wins over zone when both set. Empty both → type=all.
func BuildTop250Params(zone, year string, startRank, page, limit int, ignoreWatched bool) (map[string]string, error) {
	if startRank <= 0 {
		startRank = 1
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = javdbapi.DefaultTop250Limit
	}
	var t, tv string
	switch {
	case year != "":
		t, tv = "year", year
	case zone != "":
		z, ok := model.Zones[zone]
		if !ok {
			return nil, fmt.Errorf("zone must be one of censored|uncensored|western|fc2")
		}
		t, tv = "video_type", strconv.Itoa(z)
	default:
		t, tv = "all", "all"
	}
	iw := "false"
	if ignoreWatched {
		iw = "true"
	}
	return map[string]string{
		"type":           t,
		"type_value":     tv,
		"start_rank":     strconv.Itoa(startRank),
		"page":           strconv.Itoa(page),
		"limit":          strconv.Itoa(limit),
		"ignore_watched": iw,
	}, nil
}

// Movies 携带取消信号请求 GET /api/v1/rankings。
func (e *Endpoint) Movies(ctx context.Context, zone, period string) (model.PagePayload, error) {
	var data map[string]json.RawMessage
	err := e.c.GetJSONContext(ctx, "/api/v1/rankings", map[string]string{
		"type": normalizeZone(zone), "period": RankingPeriod(period),
	}, &data)
	return model.PagePayload(data), err
}

// Actors 携带取消信号请求 GET /api/v1/rankings/actors。
func (e *Endpoint) Actors(ctx context.Context, period string) (model.PagePayload, error) {
	var data map[string]json.RawMessage
	err := e.c.GetJSONContext(ctx, "/api/v1/rankings/actors", map[string]string{
		"type": RankingPeriod(period),
	}, &data)
	return model.PagePayload(data), err
}

// Playback 携带取消信号请求 GET /api/v1/rankings/playback。
func (e *Endpoint) Playback(ctx context.Context, zone, period string) (model.PagePayload, error) {
	var data map[string]json.RawMessage
	err := e.c.GetJSONContext(ctx, "/api/v1/rankings/playback", map[string]string{
		"filter_by": normalizeZone(zone), "period": RankingPeriod(period),
	}, &data)
	return model.PagePayload(data), err
}

// Top250 携带取消信号请求 GET /api/v1/movies/top（需登录）。
func (e *Endpoint) Top250(ctx context.Context, zone, year string, startRank, page, limit int, ignoreWatched bool) (model.PagePayload, error) {
	params, err := BuildTop250Params(zone, year, startRank, page, limit, ignoreWatched)
	if err != nil {
		return nil, err
	}
	var data map[string]json.RawMessage
	err = e.c.GetJSONContext(ctx, "/api/v1/movies/top", params, &data)
	return model.PagePayload(data), err
}
