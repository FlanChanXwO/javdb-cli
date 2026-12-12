// Package entity defines entity metadata and filmography queries.
package entity

import (
	"context"
	"encoding/json"
)

const (
	// KindActor selects performers.
	KindActor = "actor"
	// KindSeries selects a movie series.
	KindSeries = "series"
	// KindMaker selects studios.
	KindMaker = "maker"
	// KindDirector selects directors.
	KindDirector = "director"
	// KindCode selects number prefixes.
	KindCode = "code"
	// KindList selects movie lists.
	KindList = "list"
)

// Entity retains exact source identity and metadata.
type Entity struct {
	ID     string
	Name   string
	Fields map[string]any
}

// Reader retrieves metadata for a known source-local entity ID.
type Reader interface {
	Get(ctx context.Context, kind, id string) (Entity, error)
}

// Searcher retrieves one page of a named entity dimension.
type Searcher interface {
	Search(context.Context, SearchRequest) (Page, error)
}

// Page retains ranked entities and all source page fields.
type Page struct {
	Items []Entity
	Data  map[string]json.RawMessage
}

// SearchRequest selects one page of matching entities of the given kind.
type SearchRequest struct {
	Kind    string
	Keyword string
	Page    int
}
