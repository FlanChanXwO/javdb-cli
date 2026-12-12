package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// GetMovie retrieves a movie by ID.
func (c *Client) GetMovie(ctx context.Context, id string) (movie.Movie, error) {
	r, err := c.GetMovieResponse(ctx, id)
	return r.Movie, err
}

// ResolveMovieNumber prefers a full match and accepts a unique formatting equivalent.
func (c *Client) ResolveMovieNumber(ctx context.Context, n string) (string, error) {
	return c.api.Movie.ResolveMovieID(ctx, n)
}

// ResolveMovieNumberExact requires a case-insensitive full match.
func (c *Client) ResolveMovieNumberExact(ctx context.Context, n string) (string, error) {
	return c.api.Movie.ResolveMovieIDExact(ctx, n)
}

// ListMovieMagnets returns the movie's magnets with their URIs.
func (c *Client) ListMovieMagnets(ctx context.Context, id string) ([]movie.Magnet, error) {
	v, err := c.api.Movie.MovieMagnets(ctx, id)
	if v == nil {
		return nil, err
	}
	out := make([]movie.Magnet, len(v))
	for i, f := range v {
		out[i] = movie.Magnet{Name: scalar.String(f["name"]), URI: magnetURI(f), Fields: f}
	}
	return out, err
}

// ListMovieReviews retrieves one page of reviews with the default page size.
func (c *Client) ListMovieReviews(ctx context.Context, id string, r movie.ReviewsRequest) ([]movie.Review, error) {
	return c.QueryMovieReviews(ctx, id, javdbapi.ReviewQuery{Page: r.Page})
}

// QueryMovieReviews retrieves reviews with an optional page size.
func (c *Client) QueryMovieReviews(ctx context.Context, id string, r javdbapi.ReviewQuery) ([]movie.Review, error) {
	v, err := c.api.Movie.MovieComments(ctx, id, r.Page, r.Limit)
	if v == nil {
		return nil, err
	}
	out := make([]movie.Review, len(v))
	for i, f := range v {
		out[i] = movie.Review{ID: sourceID(f["id"]), Content: scalar.String(f["content"]), Fields: f}
	}
	return out, err
}

// GetMovieResponse returns the raw response, data and movie from one request.
func (c *Client) GetMovieResponse(ctx context.Context, id string) (javdbapi.MovieResponse, error) {
	response, err := c.api.Movie.Detail(ctx, id)
	return javdbapi.MovieResponse{Data: response.Data, Raw: response.Raw, Movie: projectMovie(response.Fields)}, err
}
