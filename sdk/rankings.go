package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
	"github.com/FlanChanXwO/javdb-cli/sdk/ranking"
)

// ListMovieRankings returns ranked movies for a zone and period.
func (c *Client) ListMovieRankings(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := c.api.Rankings.Movies(ctx, zone, period)
	return projectMoviePage(v), err
}

// ListActorRankings returns ranked actors for a period.
func (c *Client) ListActorRankings(ctx context.Context, period string) (entity.Page, error) {
	v, err := c.api.Rankings.Actors(ctx, period)
	return entity.Page{Items: projectEntities(v.Named("actors")), Data: v}, err
}

// ListPlaybackRankings returns playback rankings for a zone and period.
func (c *Client) ListPlaybackRankings(ctx context.Context, zone, period string) (movie.Page, error) {
	v, err := c.api.Rankings.Playback(ctx, zone, period)
	return projectMoviePage(v), err
}

// Top250 retrieves one filtered page of the Top 250.
func (c *Client) Top250(ctx context.Context, r ranking.Top250Request) (movie.Page, error) {
	v, err := c.api.Rankings.Top250(ctx, r.Zone, r.Year, r.StartRank, r.Page, r.Limit, r.IgnoreWatched)
	return projectMoviePage(v), err
}
