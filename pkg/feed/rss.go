package feed

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"lmorchard.com/pkg/models"
)

type RSS struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel RSSChannel `xml:"channel"`
}

type RSSChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	AtomLink    AtomLink  `xml:"atom:link"`
	Items       []RSSItem `xml:"item"`
}

type AtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type RSSItem struct {
	Title       string      `xml:"title"`
	Link        string      `xml:"link"`
	GUID        RSSGUID     `xml:"guid"`
	PubDate     string      `xml:"pubDate"`
	Description CDATAString `xml:"description"`
}

type RSSGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type CDATAString struct {
	Value string `xml:",cdata"`
}

func GenerateVitalityRSS(baseURL string, store models.VitalityStore, bench models.BenchStatus) ([]byte, error) {
	feed := RSS{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: RSSChannel{
			Title:       "Les Orchard — Vitality Log",
			Link:        baseURL,
			Description: "Rolling daily dispatches and personal signal from lmorchard.com",
			AtomLink: AtomLink{
				Href: fmt.Sprintf("%s/feed.xml", baseURL),
				Rel:  "self",
				Type: "application/rss+xml",
			},
		},
	}

	for _, day := range store.Days {
		t, err := time.Parse("2006-01-02", day.Date)
		if err != nil {
			t = time.Now()
		}
		// Format pubDate as RFC1123Z
		pubDate := t.Format(time.RFC1123Z)

		var sb strings.Builder
		if day.Badge == "Today" && bench.Status != "" {
			sb.WriteString(fmt.Sprintf("<p><strong>On the bench:</strong> %s</p>\n", bench.Status))
		}

		for _, entry := range day.Entries {
			sb.WriteString(fmt.Sprintf("<h4>%s", entry.SourceLabel))
			if entry.Summary != "" {
				sb.WriteString(fmt.Sprintf(" · %s", entry.Summary))
			}
			if entry.Time != "" {
				sb.WriteString(fmt.Sprintf(" · %s", entry.Time))
			}
			sb.WriteString("</h4>\n")

			if entry.Title != "" && entry.URL != "" {
				sb.WriteString(fmt.Sprintf("<p><a href=\"%s\"><strong>%s</strong></a></p>\n", entry.URL, entry.Title))
			}
			if entry.Excerpt != "" {
				sb.WriteString(fmt.Sprintf("<p>%s</p>\n", entry.Excerpt))
			}
			if entry.ContentHTML != "" {
				sb.WriteString(fmt.Sprintf("<div>%s</div>\n", entry.ContentHTML))
			}

			if len(entry.Items) > 0 {
				sb.WriteString("<ul>\n")
				for _, item := range entry.Items {
					sb.WriteString(fmt.Sprintf("<li><a href=\"%s\">%s</a>", item.URL, item.Title))
					if item.Notes != "" {
						sb.WriteString(fmt.Sprintf(" — <em>%s</em>", item.Notes))
					}
					if len(item.Tags) > 0 {
						sb.WriteString(fmt.Sprintf(" (<em>#%s</em>)", strings.Join(item.Tags, " #")))
					}
					sb.WriteString("</li>\n")
				}
				sb.WriteString("</ul>\n")
			}

			if len(entry.Podcasts) > 0 {
				sb.WriteString("<ul>\n")
				for _, pod := range entry.Podcasts {
					sb.WriteString("<li>")
					if pod.PodcastURL != "" {
						sb.WriteString(fmt.Sprintf("<strong><a href=\"%s\">%s</a></strong>: ", pod.PodcastURL, pod.PodcastTitle))
					} else {
						sb.WriteString(fmt.Sprintf("<strong>%s</strong>: ", pod.PodcastTitle))
					}
					if pod.EpisodeURL != "" {
						sb.WriteString(fmt.Sprintf("<a href=\"%s\">%s</a>", pod.EpisodeURL, pod.EpisodeTitle))
					} else {
						sb.WriteString(fmt.Sprintf("<span>%s</span>", pod.EpisodeTitle))
					}
					if pod.DurationMin > 0 {
						sb.WriteString(fmt.Sprintf(" (%d min)", pod.DurationMin))
					}
					sb.WriteString("</li>\n")
				}
				sb.WriteString("</ul>\n")
			}

			if len(entry.Posts) > 0 {
				sb.WriteString("<ul>\n")
				for _, p := range entry.Posts {
					prefix := ""
					if p.BoostedBy && p.BoostAuthor != "" {
						prefix = fmt.Sprintf("<strong>Boosted %s:</strong> ", p.BoostAuthor)
					}
					sb.WriteString(fmt.Sprintf("<li>%s%s (<a href=\"%s\">toot</a>)</li>\n", prefix, p.ContentHTML, p.URL))
				}
				sb.WriteString("</ul>\n")
			}
		}

		feed.Channel.Items = append(feed.Channel.Items, RSSItem{
			Title:   fmt.Sprintf("Vitality Log: %s", day.Label),
			Link:    fmt.Sprintf("%s/#%s", baseURL, day.Date),
			GUID:    RSSGUID{IsPermaLink: false, Value: fmt.Sprintf("lmorchard:vitality:%s", day.Date)},
			PubDate: pubDate,
			Description: CDATAString{
				Value: sb.String(),
			},
		})
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
