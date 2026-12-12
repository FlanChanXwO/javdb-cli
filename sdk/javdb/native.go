// Package javdb exposes native JavDB responses alongside the common domains.
package javdb

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// RawResponse is the actual HTTP response before envelope decoding.
// Body can contain partial bytes when reading fails. Treat authenticated bodies as private.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// MovieResponse preserves every data field and a common projection from the same request.
type MovieResponse struct {
	Data  map[string]json.RawMessage
	Raw   RawResponse
	Movie movie.Movie
}

// MovieReader retrieves the native movie response and its common projection.
type MovieReader interface {
	GetMovie(ctx context.Context, id string) (MovieResponse, error)
}

// Searcher retrieves a single search page, including all requested dimensions in Data.
type Searcher interface {
	Search(context.Context, SearchQuery) (movie.Page, error)
}

// Browser retrieves a single page of JavDB browse results.
type Browser interface {
	Browse(context.Context, BrowseQuery) (movie.Page, error)
}

// ReviewReader retrieves a review page with JavDB's page size control.
type ReviewReader interface {
	ListMovieReviews(ctx context.Context, id string, query ReviewQuery) ([]movie.Review, error)
}

// EntityResolver resolves a reference within a JavDB entity kind and zone.
type EntityResolver interface {
	Resolve(ctx context.Context, kind, ref, zone string) (string, error)
}

// FilmographyReader retrieves works for a JavDB entity, using source filters.
type FilmographyReader interface {
	ListMovies(ctx context.Context, kind, id string, query EntityMoviesQuery) (movie.Page, error)
	AllMovies(ctx context.Context, kind, id string, query EntityMoviesQuery, maxPages int) ([]movie.Movie, error)
}

// EntityService groups the entity capabilities provided by the JavDB client.
type EntityService interface {
	entity.Reader
	entity.Searcher
	EntityResolver
	FilmographyReader
}

// Client exposes JavDB-specific operations through the shared source.
type Client interface {
	MovieReader
	Searcher
	Browser
	ReviewReader
}
