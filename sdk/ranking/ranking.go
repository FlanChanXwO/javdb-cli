// Package ranking defines the existing JavDB ranking queries.
package ranking

import ()

// Top250Request selects one TOP250 page.
type Top250Request struct {
	Zone          string
	Year          string
	StartRank     int
	Page          int
	Limit         int
	IgnoreWatched bool
}
