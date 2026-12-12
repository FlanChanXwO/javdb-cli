// Package library defines personal watch state and collections.
package library

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

const (
	// StatusWatched records a movie as watched.
	StatusWatched = "watched"
	// StatusWantToWatch records a movie as wanted.
	StatusWantToWatch = "want_watch"
)

// UpdateRequest submits watch status and review together in one remote operation.
type UpdateRequest struct {
	Status  string
	Score   int
	Content string
}

// EntryWriter updates or removes a movie entry for the current account.
type EntryWriter interface {
	UpdateEntry(ctx context.Context, movieID string, request UpdateRequest) (movie.Review, error)
	RemoveEntry(ctx context.Context, movieID string) (bool, error)
}

// Service groups account library writes and collection reads.
type Service interface {
	EntryWriter
	AllWatched(context.Context) ([]movie.Movie, error)
	AllWantToWatch(context.Context) ([]movie.Movie, error)
	ListRecent(context.Context) ([]movie.Movie, error)
	AllCollected(ctx context.Context, kind string) ([]entity.Entity, error)
}
