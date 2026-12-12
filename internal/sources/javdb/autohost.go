package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/route"
	"github.com/FlanChanXwO/javdb-cli/sdk/routing"
)

// routingDomain 使用独立探测请求执行显式线路选择。
type routingDomain struct {
	routing.Service
}

// Routing 返回线路发现与探测能力。
func (c *Client) Routing() routing.Service { return routingDomain{} }

// Select 通过真实 /startup 探测选择最快的 JavDB App API host。
//
// 它显式联网选线，返回具体 URL；不会让 javdb.New(WithHost("auto")) 自动联网。调用方应先
// 验证 route cache 中的 PreferredHost，成功后（ReusedPreferred==true）无需写入新结果；
// 重测选择时再把 result.Host 持久化。
func (d routingDomain) Select(ctx context.Context, options routing.AutoHostOptions) (routing.AutoHostResult, error) {
	opts := route.SelectorOptions(options)
	probe, err := route.NewStartupProbe(opts)
	if err != nil {
		return routing.AutoHostResult{}, err
	}
	result, err := route.Select(ctx, opts, probe)
	if err != nil {
		return routing.AutoHostResult{}, err
	}
	return routing.AutoHostResult{
		Host:            result.Host,
		Latency:         result.Latency,
		ReusedPreferred: result.ReusedPreferred,
	}, nil
}
