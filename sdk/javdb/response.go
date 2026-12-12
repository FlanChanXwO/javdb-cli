// Package javdb exposes native JavDB responses alongside the common domains.
package javdb

import (
	"encoding/json"
	"net/http"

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

// SearchResult retains all native search dimensions and pagination metadata.
// Available data is retained alongside request or decoding errors.
type SearchResult struct {
	Data map[string]json.RawMessage
}
