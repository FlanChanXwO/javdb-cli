// Package list defines list discovery, metadata, and movie membership operations.
package list

import (
	"context"
	"encoding/json"
)

// Membership reports whether a movie belongs to one of the current user's lists.
type Membership struct {
	ListID     string `json:"id"`
	Name       string `json:"name"`
	Privacy    string `json:"privacy,omitempty"`
	IsDefault  bool   `json:"is_default"`
	MovieCount int    `json:"movies_count"`
	HasMovie   bool   `json:"has_movie"`
}

// MembershipService reads and changes the movie membership of existing lists.
type MembershipService interface {
	ListMemberships(ctx context.Context, movieID string) ([]Membership, error)
	AddMovie(ctx context.Context, listID, movieID string) error
	RemoveMovie(ctx context.Context, listID, movieID string) error
}

// Reader retrieves list metadata by source-local ID.
type Reader interface {
	Get(ctx context.Context, listID string) (List, error)
}

// Service groups list lookups, discovery and membership operations.
type Service interface {
	Reader
	MembershipService
	ListMine(ctx context.Context, page, limit int, sortBy string) (Page, error)
	ListRelated(ctx context.Context, movieID string, page, limit int) (Page, error)
}

// List retains source-local identity and the complete list metadata payload.
// Fields includes creator and membership metadata returned beside the nested list.
type List struct {
	ID     string
	Name   string
	Fields map[string]any
}

// Page contains one page of lists and all response metadata.
type Page struct {
	Items []List
	Data  map[string]json.RawMessage
}
