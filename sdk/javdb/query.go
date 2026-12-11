package javdb

// SearchQuery selects a result dimension and filters a single JavDB search page.
// An empty Type uses the server default. A non-positive Limit omits the limit.
type SearchQuery struct {
	Keyword  string
	Page     int
	Limit    int
	Zone     string
	Sort     string
	FilterBy string
	Type     string
}

// BrowseQuery selects a single JavDB browse page with optional tags and sorting.
type BrowseQuery struct {
	Zone   string
	Main   []string
	TagIDs []string
	Year   string
	Month  string
	Sort   string
	Order  string
	Page   int
	Limit  int
}

// ReviewQuery configures JavDB review pagination. Non-positive Page and Limit
// use page 1 and 20 reviews.
type ReviewQuery struct {
	Page  int
	Limit int
}

// EntityMoviesQuery selects a page of works and applies JavDB filters.
type EntityMoviesQuery struct {
	Zone  string
	Page  int
	Limit int
	Sort  string
	Order string
	Main  []string
	Tags  []string
}
