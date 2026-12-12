package javdb

const (
	// ZoneCensored selects censored movies.
	ZoneCensored = "censored"
	// ZoneUncensored selects uncensored movies.
	ZoneUncensored = "uncensored"
	// ZoneWestern selects western movies.
	ZoneWestern = "western"
	// ZoneFC2 selects FC2 movies.
	ZoneFC2 = "fc2"
	// ZoneAll leaves search unrestricted by zone.
	ZoneAll = "all"
	// SearchTypeMovie selects the movie search dimension.
	SearchTypeMovie = "movie"
	// SortHit orders movies by popularity.
	SortHit = "hit"
	// SortRelease orders movies by release date.
	SortRelease = "release"
	// SortCreated orders personal lists by creation time.
	SortCreated = "created"
	// OrderDescending requests descending order.
	OrderDescending = "desc"
	// PeriodDay selects daily rankings.
	PeriodDay = "day"
	// PeriodWeek selects weekly rankings.
	PeriodWeek = "week"
	// PeriodMonth selects monthly rankings.
	PeriodMonth = "month"
	// DefaultBrowseLimit is the browse page size when Limit is non-positive.
	DefaultBrowseLimit = 20
	// DefaultEntityMoviesLimit is the entity filmography page size when Limit is non-positive.
	DefaultEntityMoviesLimit = 20
	// DefaultReviewLimit is the review page size when Limit is non-positive.
	DefaultReviewLimit = 20
	// DefaultListLimit is the personal or related list page size when limit is non-positive.
	DefaultListLimit = 20
	// DefaultTopLimit is the TOP250 page size when limit is non-positive.
	DefaultTopLimit = 20
)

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
