// Package resume loads and validates a JSON Resume (schema v1.0.0) document.
//
// Only the subset of the schema this site's resume builder actually renders is
// modeled here; unknown fields are ignored so the file can carry anything a
// full JSON Resume tool understands. Validation focuses on what breaks an ATS
// parse: missing identity, unparseable dates, and empty work entries.
package resume

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Resume is the whole document.
type Resume struct {
	Basics       Basics        `json:"basics"`
	Work         []Work        `json:"work"`
	Education    []Education   `json:"education"`
	Publications []Publication `json:"publications"`
	Skills       []Skill       `json:"skills"`
	Interests    []Interest    `json:"interests"`
	Meta         Meta          `json:"meta"`
}

type Basics struct {
	Name     string    `json:"name"`
	Label    string    `json:"label"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
	URL      string    `json:"url"`
	Summary  string    `json:"summary"`
	Location Location  `json:"location"`
	Profiles []Profile `json:"profiles"`
}

type Location struct {
	City        string `json:"city"`
	Region      string `json:"region"`
	CountryCode string `json:"countryCode"`
}

type Profile struct {
	Network  string `json:"network"`
	Username string `json:"username"`
	URL      string `json:"url"`
}

type Work struct {
	Name       string   `json:"name"`
	Position   string   `json:"position"`
	Location   string   `json:"location"`
	StartDate  string   `json:"startDate"`
	EndDate    string   `json:"endDate"`
	Summary    string   `json:"summary"`
	Highlights []string `json:"highlights"`
}

type Education struct {
	Institution string `json:"institution"`
	Area        string `json:"area"`
	StudyType   string `json:"studyType"`
	Location    string `json:"location"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
	Score       string `json:"score"`
}

type Publication struct {
	Name        string `json:"name"`
	Publisher   string `json:"publisher"`
	ReleaseDate string `json:"releaseDate"`
	Summary     string `json:"summary"`
}

type Skill struct {
	Name     string   `json:"name"`
	Level    string   `json:"level"`
	Keywords []string `json:"keywords"`
}

type Interest struct {
	Name     string   `json:"name"`
	Keywords []string `json:"keywords"`
}

type Meta struct {
	Version      string `json:"version"`
	Canonical    string `json:"canonical"`
	LastModified string `json:"lastModified"`
}

// iso8601 matches the schema's pattern: YYYY, YYYY-MM, or YYYY-MM-DD.
var iso8601 = regexp.MustCompile(`^([1-2][0-9]{3}-[0-1][0-9]-[0-3][0-9]|[1-2][0-9]{3}-[0-1][0-9]|[1-2][0-9]{3})$`)

// Load reads and parses a resume JSON file.
func Load(path string) (*Resume, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read resume: %w", err)
	}
	var r Resume
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse resume: %w", err)
	}
	return &r, nil
}

// Validate returns every problem found, not just the first, so one run of the
// builder reports the whole to-do list.
func (r *Resume) Validate() []error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if strings.TrimSpace(r.Basics.Name) == "" {
		add("basics.name is required")
	}
	if strings.TrimSpace(r.Basics.Email) == "" {
		add("basics.email is required")
	}

	for i, w := range r.Work {
		where := fmt.Sprintf("work[%d]", i)
		if strings.TrimSpace(w.Name) == "" {
			add("%s.name is required", where)
		}
		if strings.TrimSpace(w.Position) == "" {
			add("%s.position is required", where)
		}
		if !iso8601.MatchString(w.StartDate) {
			add("%s.startDate %q is not YYYY, YYYY-MM, or YYYY-MM-DD", where, w.StartDate)
		}
		// An empty endDate means "present".
		if w.EndDate != "" && !iso8601.MatchString(w.EndDate) {
			add("%s.endDate %q is not YYYY, YYYY-MM, or YYYY-MM-DD", where, w.EndDate)
		}
		if len(w.Highlights) == 0 {
			add("%s has no highlights", where)
		}
	}

	for i, e := range r.Education {
		where := fmt.Sprintf("education[%d]", i)
		if strings.TrimSpace(e.Institution) == "" {
			add("%s.institution is required", where)
		}
		if e.StartDate != "" && !iso8601.MatchString(e.StartDate) {
			add("%s.startDate %q is not YYYY, YYYY-MM, or YYYY-MM-DD", where, e.StartDate)
		}
		if e.EndDate != "" && !iso8601.MatchString(e.EndDate) {
			add("%s.endDate %q is not YYYY, YYYY-MM, or YYYY-MM-DD", where, e.EndDate)
		}
	}

	for i, p := range r.Publications {
		if strings.TrimSpace(p.Name) == "" {
			add("publications[%d].name is required", i)
		}
	}

	for i, s := range r.Skills {
		if strings.TrimSpace(s.Name) == "" {
			add("skills[%d].name is required", i)
		}
		if len(s.Keywords) == 0 {
			add("skills[%d] has no keywords", i)
		}
	}

	return errs
}
