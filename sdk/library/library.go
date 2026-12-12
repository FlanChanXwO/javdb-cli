// Package library defines personal watch state and collections.
package library

import ()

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
