// Package list defines list discovery, metadata, and movie membership operations.
package list

import (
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
