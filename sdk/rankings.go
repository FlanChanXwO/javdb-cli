package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
)

// RankingPeriod re-export.
func RankingPeriod(period string) string { return appapi.RankingPeriod(period) }

// ActorPeriod is a deprecated alias for RankingPeriod.
// Deprecated: Use RankingPeriod instead.
func ActorPeriod(period string) string { return appapi.ActorPeriod(period) }

// RankingsMovies fetches movie rankings.
func (c *Client) RankingsMovies(ctx context.Context, type_, period string) (SearchResult, error) {
	return c.api.RankingsMoviesContext(ctx, type_, period)
}

// RankingsActors fetches actor rankings; period accepts day|week|month or daily|weekly|monthly.
func (c *Client) RankingsActors(ctx context.Context, period string) (SearchResult, error) {
	return c.api.RankingsActorsContext(ctx, period)
}

// RankingsPlayback fetches playback rankings.
func (c *Client) RankingsPlayback(ctx context.Context, filterBy, period string) (SearchResult, error) {
	return c.api.RankingsPlaybackContext(ctx, filterBy, period)
}

// Top250 fetches TOP250 (auth).
func (c *Client) Top250(ctx context.Context, zone, year string, startRank, page, limit int, ignoreWatched bool) (SearchResult, error) {
	return c.api.Top250Context(ctx, zone, year, startRank, page, limit, ignoreWatched)
}
