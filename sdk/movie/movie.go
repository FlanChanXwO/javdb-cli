// Package movie defines movie queries and lossless common results.
package movie

import (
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
