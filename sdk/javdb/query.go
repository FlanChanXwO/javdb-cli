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
	// DimensionMovie selects the movie search dimension.
	DimensionMovie = "movie"
	// SortPopularity orders movies by popularity.
	SortPopularity = "hit"
	// SortReleaseDate orders movies by release date.
	SortReleaseDate = "release"
	// SortCreationTime orders personal lists by creation time.
	SortCreationTime = "created"
	// OrderDescending requests descending order.
	OrderDescending = "desc"
	// RankingPeriodDaily selects daily rankings.
	RankingPeriodDaily = "day"
	// RankingPeriodWeekly selects weekly rankings.
	RankingPeriodWeekly = "week"
	// RankingPeriodMonthly selects monthly rankings.
	RankingPeriodMonthly = "month"
	// DefaultBrowseLimit is the browse page size when Limit is non-positive.
	DefaultBrowseLimit = 20
	// DefaultEntityMoviesLimit is the entity filmography page size when Limit is non-positive.
	DefaultEntityMoviesLimit = 20
	// DefaultReviewLimit is the review page size when Limit is non-positive.
	DefaultReviewLimit = 20
	// DefaultListLimit is the personal or related list page size when limit is non-positive.
	DefaultListLimit = 20
	// DefaultTop250Limit is the TOP250 page size when limit is non-positive.
	DefaultTop250Limit = 20
)

// SearchQuery selects a result dimension and filters a single JavDB search page.
// An empty Dimension uses the server default. A non-positive Limit omits the limit.
type SearchQuery struct {
	Keyword   string
	Page      int
	Limit     int
	Zone      string
	Sort      string
	FilterBy  string
	Dimension string
}

// BrowseQuery selects a single JavDB browse page with optional tags and sorting.
type BrowseQuery struct {
	Zone      string
	MainFlags []string
	TagIDs    []string
	Year      string
	Month     string
	Sort      string
	Order     string
	Page      int
	Limit     int
}

// ReviewQuery configures JavDB review pagination. Non-positive Page and Limit
// use page 1 and 20 reviews.
type ReviewQuery struct {
	Page  int
	Limit int
}

// EntityMoviesQuery selects a page of works and applies JavDB filters.
type EntityMoviesQuery struct {
	Zone      string
	Page      int
	Limit     int
	Sort      string
	Order     string
	MainFlags []string
	TagIDs    []string
}
