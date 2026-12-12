// Package imagesearch defines image uploads, provider results, and candidate-to-movie linking.
package imagesearch

import (
	"context"
	"time"

	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// Source selects the builtin provider or an explicit HTTP(S) endpoint with resolved headers.
type Source struct {
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// Request contains raw JPEG/PNG/WEBP bytes to upload, up to 8 MiB.
type Request struct {
	Image    []byte `json:"image"`
	Filename string `json:"filename,omitempty"`
	Source   Source `json:"source,omitempty"`
	// BypassCache skips cache reads and writes for this request.
	BypassCache bool `json:"bypass_cache,omitempty"`
}

// Frame describes one matching video frame.
type Frame struct {
	ImageName    string  `json:"image_name,omitempty"`
	Similarity   float64 `json:"similarity,omitempty"`
	Timestamp    string  `json:"timestamp,omitempty"`
	ThumbnailURL string  `json:"thumbnail_url,omitempty"`
}

// Candidate contains a video number and its best similarity with supporting frames.
type Candidate struct {
	Number     string  `json:"video_code"`
	Similarity float64 `json:"best_similarity,omitempty"`
	Frames     []Frame `json:"frames,omitempty"`
}

// Response retains provider identity and candidate order.
type Response struct {
	Source     string      `json:"source"`
	Candidates []Candidate `json:"candidates"`
}

// Cache stores candidates under source-prefixed image keys; private images and credentials stay outside the cache.
type Cache interface {
	Get(context.Context, string) (Response, bool, error)
	Put(context.Context, string, Response) error
}

// Options configures the existing three-request, 30/60-second backoff and 60-second request timeout defaults.
type Options struct {
	Cache Cache
	// MaxAttempts includes the initial request. Values <= 0 use three total attempts.
	MaxAttempts    int
	RetryWait      time.Duration
	RequestTimeout time.Duration
}

// LinkOptions selects whether candidate linking also fetches full movie details.
type LinkOptions struct {
	// SkipMovieDetail performs strict number-to-ID resolution and skips full details.
	// Reference and magnet paths need only the movie ID.
	// The default false resolves the ID and fetches full details.
	SkipMovieDetail bool
}

// LinkError identifies one candidate's failing stage, code and message.
type LinkError struct {
	Stage   string `json:"stage"`
	Code    string `json:"code"`
	Message string `json:"message"`
	cause   error
}

// Unwrap returns the underlying candidate lookup failure.
func (e *LinkError) Unwrap() error { return e.cause }

// Match pairs a provider candidate with its resolved movie or partial failure.
type Match struct {
	Candidate Candidate   `json:"candidate"`
	MovieID   string      `json:"movie_id,omitempty"`
	Movie     movie.Movie `json:"movie,omitempty"`
	Error     *LinkError  `json:"error,omitempty"`
}

// LinkResult retains the provider response and ordered candidate matches.
type LinkResult struct {
	Response Response `json:"reverse_search"`
	Matches  []Match  `json:"matches"`
}

// Error formats a candidate linking failure.
func (e *LinkError) Error() string {
	if e == nil {
		return "image search error"
	}
	return e.Stage + ": " + e.Code + ": " + e.Message
}

// Service uploads images and links candidates using strict movie-number matching.
type Service interface {
	Search(ctx context.Context, request Request) (Response, error)
	SearchAndLink(ctx context.Context, request Request, options LinkOptions) (LinkResult, error)
}

// MovieResolver provides authenticated exact lookup without replaying provider uploads.
type MovieResolver interface {
	movie.ExactNumberResolver
	movie.Reader
}
