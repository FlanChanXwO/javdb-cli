package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/route"
	"github.com/FlanChanXwO/javdb-cli/sdk/routing"
)

// SelectHost probes startup endpoints and reuses a verified preferred host when available.
func (c *Client) SelectHost(ctx context.Context, options routing.SelectOptions) (routing.Selection, error) {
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
