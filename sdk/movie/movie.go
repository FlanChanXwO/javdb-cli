// Package movie defines movie queries and lossless common results.
package movie

import (
	"context"
	"encoding/json"
)

// Movie retains source-local identity and all source fields.
type Movie struct {
	ID              string
	Number          string
	Title           string
	ReleaseDate     string
	ThumbnailURL    string
	PreviewVideoURL string
	DurationMinutes *int64 // Nil means the source supplied no positive duration.
	Fields          map[string]any
}

// Magnet retains a magnet's source fields.
type Magnet struct {
	Name   string
	URI    string
	Fields map[string]any
}

// Review retains a review's source-local identity and fields.
type Review struct {
	ID      string
	Content string
	Fields  map[string]any
}

// Page retains the complete query data, including non-movie search dimensions.
type Page struct {
	Items []Movie
	Data  map[string]json.RawMessage
}

// SearchRequest selects one page of movie results by keyword.
type SearchRequest struct {
	Keyword string
	Page    int
}

// ReviewsRequest selects one page of movie reviews.
type ReviewsRequest struct {
	Page int
}

// Reader retrieves a movie by its source-local ID.
type Reader interface {
	Get(ctx context.Context, id string) (Movie, error)
}

// NumberResolver resolves a number using exact or unambiguous formatting-equivalent matches.
type NumberResolver interface {
	ResolveNumber(ctx context.Context, number string) (string, error)
}

// ExactNumberResolver resolves a number using case-insensitive full equality.
type ExactNumberResolver interface {
	ResolveNumberExact(ctx context.Context, number string) (string, error)
}

// Searcher retrieves one page of movie results.
type Searcher interface {
	Search(context.Context, SearchRequest) (Page, error)
}

// MagnetReader retrieves the magnets listed for a movie.
type MagnetReader interface {
	ListMagnets(ctx context.Context, id string) ([]Magnet, error)
}

// ReviewReader retrieves a page of reviews for a movie.
type ReviewReader interface {
	ListReviews(ctx context.Context, id string, request ReviewsRequest) ([]Review, error)
}

// Service groups the movie capabilities provided by the JavDB client.
type Service interface {
	Reader
	NumberResolver
	ExactNumberResolver
	Searcher
	MagnetReader
	ReviewReader
}
