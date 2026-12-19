package models

type BenchStatus struct {
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
	Source    string `json:"source,omitempty"`
}

type VitalityStore struct {
	UpdatedAt string      `json:"updated_at"`
	Days      []DayBucket `json:"days"`
}

type DayBucket struct {
	Date    string  `json:"date"`
	Label   string  `json:"label"`
	Badge   string  `json:"badge,omitempty"`
	Entries []Entry `json:"entries"`
}

type Entry struct {
	Type        string         `json:"type"`
	SourceLabel string         `json:"source_label"`
	Time        string         `json:"time,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	ContentHTML string         `json:"content_html,omitempty"`
	Title       string         `json:"title,omitempty"`
	URL         string         `json:"url,omitempty"`
	Excerpt     string         `json:"excerpt,omitempty"`
	CoverImage  string         `json:"cover_image,omitempty"`
	Channel     string         `json:"channel,omitempty"`
	SVGThumb    string         `json:"svg_thumb,omitempty"`
	Items       []BookmarkItem `json:"items,omitempty"`
	Podcasts    []PodcastItem  `json:"podcasts,omitempty"`
	Posts       []SocialItem   `json:"posts,omitempty"`
	Photos      []PhotoItem    `json:"photos,omitempty"`
	MoreURL     string         `json:"more_url,omitempty"`
	MoreLabel   string         `json:"more_label,omitempty"`
}

type BookmarkItem struct {
	Title      string   `json:"title"`
	URL        string   `json:"url"`
	Notes      string   `json:"notes,omitempty"`
	FaviconURL string   `json:"favicon_url,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

type PodcastItem struct {
	PodcastTitle string `json:"podcast_title"`
	PodcastURL   string `json:"podcast_url,omitempty"`
	PodcastImage string `json:"podcast_image,omitempty"`
	EpisodeTitle string `json:"episode_title"`
	EpisodeURL   string `json:"episode_url"`
	Time         string `json:"time,omitempty"`
	DurationMin  int    `json:"duration_min,omitempty"`
}

type SocialItem struct {
	ContentHTML   string      `json:"content_html"`
	URL           string      `json:"url"`
	Time          string      `json:"time,omitempty"`
	Photos        []PhotoItem `json:"photos,omitempty"`
	BoostedBy     bool        `json:"boosted,omitempty"`
	BoostAuthor   string      `json:"boost_author,omitempty"`
	BoostAuthorURL string     `json:"boost_author_url,omitempty"`
}

type PhotoItem struct {
	URL        string `json:"url"`
	PreviewURL string `json:"preview_url,omitempty"`
	Type       string `json:"type,omitempty"`
	Alt        string `json:"alt,omitempty"`
	SVG        string `json:"svg,omitempty"`
}

// Page is a standalone prose page rendered from a Markdown file under
// templates/pages/. Slug comes from frontmatter, falling back to the filename.
// These are hand-edited content pages (/now, /uses, ...) rather than
// data-driven views of the vitality log.
type Page struct {
	Title   string `yaml:"title"`
	Slug    string `yaml:"slug"`
	Summary string `yaml:"summary,omitempty"`

	// Rendered output
	HTML string `yaml:"-"`

	// Bookkeeping
	SourcePath string `yaml:"-"`
	Path       string `yaml:"-"` // output path relative to build root, e.g. "now"
}
