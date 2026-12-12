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
	// StatusWantWatch records a movie as wanted.
	StatusWantWatch = "want_watch"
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
	AllWanted(context.Context) ([]movie.Movie, error)
	AllRecent(context.Context) ([]movie.Movie, error)
	AllCollected(context.Context, string) ([]entity.Entity, error)
}
