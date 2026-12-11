// Package ranking defines the existing JavDB ranking queries.
package ranking

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// TopRequest selects one TOP250 page.
type TopRequest struct {
	Zone          string
	Year          string
	StartRank     int
	Page          int
	Limit         int
	IgnoreWatched bool
}

// Service fetches movie and actor rankings.
type Service interface {
	Movies(context.Context, string, string) (movie.Page, error)
	Actors(context.Context, string) (entity.Page, error)
	Playback(context.Context, string, string) (movie.Page, error)
	Top250(context.Context, TopRequest) (movie.Page, error)
}
