// Package imagesearch defines image uploads, provider results, and candidate-to-movie linking.
package imagesearch

import (
	"context"
	"time"

	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// ReverseSearchSource selects the builtin provider or an explicit HTTP(S) endpoint with resolved headers.
type ReverseSearchSource struct {
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// ReverseSearchRequest contains raw JPEG/PNG/WEBP bytes to upload, up to 8 MiB.
type ReverseSearchRequest struct {
	Image    []byte              `json:"image"`
	Filename string              `json:"filename,omitempty"`
	Source   ReverseSearchSource `json:"source,omitempty"`
	// BypassCache skips cache reads and writes for this request.
	BypassCache bool `json:"bypass_cache,omitempty"`
}

// ReverseSearchFrame describes one matching video frame.
type ReverseSearchFrame struct {
	ImageName    string  `json:"image_name,omitempty"`
	Similarity   float64 `json:"similarity,omitempty"`
	Timestamp    string  `json:"timestamp,omitempty"`
	ThumbnailURL string  `json:"thumbnail_url,omitempty"`
}

// ReverseSearchCandidate contains a video number and its best similarity with supporting frames.
type ReverseSearchCandidate struct {
	VideoCode  string               `json:"video_code"`
	Similarity float64              `json:"best_similarity,omitempty"`
	Frames     []ReverseSearchFrame `json:"frames,omitempty"`
}

// ReverseSearchResponse retains provider identity and candidate order.
type ReverseSearchResponse struct {
	Source     string                   `json:"source"`
	Candidates []ReverseSearchCandidate `json:"candidates"`
}

// ReverseSearchCache stores candidates under source-prefixed image keys; private images and credentials stay outside the cache.
type ReverseSearchCache interface {
	Get(context.Context, string) (ReverseSearchResponse, bool, error)
	Put(context.Context, string, ReverseSearchResponse) error
}

// ReverseSearchOptions configures the existing three-request, 30/60-second backoff and 60-second request timeout defaults.
type ReverseSearchOptions struct {
	Cache          ReverseSearchCache
	Retries        int
	RetryWait      time.Duration
	RequestTimeout time.Duration
}

// ImageSearchOptions selects whether candidate linking also fetches full movie details.
type ImageSearchOptions struct {
	// SkipMovieDetail performs strict number-to-ID resolution and skips full details.
	// Reference and magnet paths need only the movie ID.
	// The default false resolves the ID and fetches full details.
	SkipMovieDetail bool
}

// ImageSearchError identifies one candidate's failing stage, code and message.
type ImageSearchError struct {
	Stage   string `json:"stage"`
	Code    string `json:"code"`
	Message string `json:"message"`
	cause   error
}

// Unwrap returns the underlying candidate lookup failure.
func (e *ImageSearchError) Unwrap() error { return e.cause }

// ImageSearchMatch pairs a provider candidate with its resolved movie or partial failure.
type ImageSearchMatch struct {
	Candidate ReverseSearchCandidate `json:"candidate"`
	MovieID   string                 `json:"movie_id,omitempty"`
	Movie     movie.Movie            `json:"movie,omitempty"`
	Error     *ImageSearchError      `json:"error,omitempty"`
}

// ImageSearchResult retains the provider response and ordered candidate matches.
type ImageSearchResult struct {
	ReverseSearch ReverseSearchResponse `json:"reverse_search"`
	Matches       []ImageSearchMatch    `json:"matches"`
}

// Error formats a candidate linking failure.
func (e *ImageSearchError) Error() string {
	if e == nil {
		return "image search error"
	}
	return e.Stage + ": " + e.Code + ": " + e.Message
}

// Service uploads images and links candidates using strict movie-number matching.
type Service interface {
	Search(context.Context, ReverseSearchRequest) (ReverseSearchResponse, error)
	SearchAndLink(context.Context, ReverseSearchRequest, ImageSearchOptions) (ImageSearchResult, error)
}

// MovieResolver provides authenticated exact lookup without replaying provider uploads.
type MovieResolver interface {
	movie.ExactNumberResolver
	movie.Reader
}
