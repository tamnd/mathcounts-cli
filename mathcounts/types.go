package mathcounts

// Competition is one past competition resource from mathcounts.org.
type Competition struct {
	Rank  int    `json:"rank"`
	Year  int    `json:"year"`
	Level string `json:"level"` // chapter, state, national, school
	Title string `json:"title"`
	URL   string `json:"url"`
}

// POTW is one "Problem of the Week" from mathcounts.org.
type POTW struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
	ImageURL    string `json:"image_url,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
}

// Info holds aggregate information about available competitions.
type Info struct {
	Site      string `json:"site"`
	MinYear   int    `json:"min_year"`
	MaxYear   int    `json:"max_year"`
	TotalComp int    `json:"total_competitions"`
}
