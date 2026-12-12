// Package ranking defines the existing JavDB ranking queries.
package ranking

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Top250Request selects one TOP250 page.
type Top250Request struct {
	Zone          string
	Year          string
	StartRank     int
	Page          int
	Limit         int
	IgnoreWatched bool
}

// Service fetches movie and actor rankings.
type Service interface {
	ListMovies(ctx context.Context, zone, period string) (movie.Page, error)
	ListActors(ctx context.Context, period string) (entity.Page, error)
	ListPlaybackMovies(ctx context.Context, zone, period string) (movie.Page, error)
	Top250(ctx context.Context, request Top250Request) (movie.Page, error)
}
