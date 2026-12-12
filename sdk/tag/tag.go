// Package tag defines remote tag taxonomy data.
package tag

// Taxonomy contains one zone's bilingual taxonomy.
type Taxonomy struct {
	Zone       string     `json:"zone"`
	ZoneCode   int        `json:"type"`
	Categories []Category `json:"categories"`
}

// Category groups tags using its exact source-local ID.
type Category struct {
	ID     string `json:"id"`
	NameEN string `json:"name_en"`
	NameZH string `json:"name_zh"`
	Tags   []Tag  `json:"tags"`
}

// Tag retains its source-local ID and English/Traditional Chinese names.
type Tag struct {
	ID     string `json:"id"`
	NameEN string `json:"name_en"`
	NameZH string `json:"name_zh"`
}
