package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/route"
	"github.com/FlanChanXwO/javdb-cli/sdk/routing"
)

// hostSelector 使用独立探测请求执行显式线路选择。
type hostSelector struct {
	routing.Selector
}

// Routing 返回线路发现与探测能力。
func (c *Client) Routing() routing.Selector { return hostSelector{} }

// Select 通过真实 /startup 探测选择最快的 JavDB App API host。
//
// 它显式联网选线，返回具体 URL；不会让 javdb.New(WithHost("auto")) 自动联网。调用方应先
// 首次验证 route cache 中的 PreferredHost 成功时直接复用，跳过发现与全量测速，
// 此时 PreferredHostReused 为 true，无需写入缓存；重测选择时再持久化 result.Host。
func (d hostSelector) Select(ctx context.Context, options routing.SelectOptions) (routing.Selection, error) {
	opts := route.SelectorOptions(options)
	probe, err := route.NewStartupProbe(opts)
	if err != nil {
		return routing.Selection{}, err
	}
	result, err := route.Select(ctx, opts, probe)
	if err != nil {
		return routing.Selection{}, err
	}
	return routing.Selection{
		Host:                result.Host,
		Latency:             result.Latency,
		PreferredHostReused: result.ReusedPreferred,
	}, nil
}
