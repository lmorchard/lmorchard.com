package main

import (
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"

	"lmorchard.com/pkg/models"
)

// RawItem mirrors me-to-markdown export JSON items
type RawItem struct {
	ID         string                 `json:"id"`
	Source     string                 `json:"source"`
	Timestamp  string                 `json:"timestamp"`
	URL        string                 `json:"url"`
	Title      string                 `json:"title"`
	Summary    string                 `json:"summary"`
	Tags       []string               `json:"tags"`
	Media      []MediaItem            `json:"media"`
	Metadata   map[string]interface{} `json:"metadata"`
	RawPayload map[string]interface{} `json:"raw_payload"`
}

type MediaItem struct {
	Type        string `json:"type"`
	URL         string `json:"url"`
	PreviewURL  string `json:"preview_url"`
	Description string `json:"description"`
}

// Blog RSS Feed XML
type BlogRSS struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			PubDate     string `xml:"pubDate"`
			Description string `xml:"description"`
		} `xml:"item"`
	} `xml:"channel"`
}

func main() {
	var (
		sinceDays  = flag.Int("days", 7, "Number of past days to roll up")
		blogRSSURL = flag.String("blog-rss", "https://blog.lmorchard.com/index.rss", "URL for blog RSS feed")
		outFile    = flag.String("out", "data/vitality.json", "Output vitality.json path")
		tzName     = flag.String("tz", "America/Los_Angeles", "IANA timezone for day bucketing and display")
	)
	flag.Parse()

	loc, err := time.LoadLocation(*tzName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading timezone %q: %v\n", *tzName, err)
		os.Exit(1)
	}

	now := time.Now().In(loc)
	cutoff := now.AddDate(0, 0, -*sinceDays)

	// 1. Fetch from me-to-markdown export
	exhaustItems, err := fetchExhaust(*sinceDays)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to export exhaust: %v\n", err)
	}

	// 2. Fetch Blog posts from RSS
	blogItems, err := fetchBlogPosts(*blogRSSURL, cutoff)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to fetch blog posts: %v\n", err)
	}

	// 3. Bucket into days (YYYY-MM-DD) in target timezone
	dayMap := make(map[string]*models.DayBucket)

	// Pre-populate days
	for i := 0; i <= *sinceDays; i++ {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		label := d.Format("January 02, 2006")
		badge := ""
		if i == 0 {
			badge = "Today"
		} else if i == 1 {
			badge = "Yesterday"
		}
		dayMap[dateStr] = &models.DayBucket{
			Date:    dateStr,
			Label:   label,
			Badge:   badge,
			Entries: []models.Entry{},
		}
	}

	// Group blog items
	for _, b := range blogItems {
		dateStr := b.Date.In(loc).Format("2006-01-02")
		if bucket, exists := dayMap[dateStr]; exists {
			bucket.Entries = append(bucket.Entries, models.Entry{
				Type:        "blog",
				SourceLabel: "🧾 Blog Post",
				Summary:     "blog.lmorchard.com",
				Title:       b.Title,
				URL:         b.URL,
				Excerpt:     b.Excerpt,
				CoverImage:  b.CoverImage,
				SVGThumb:    b.SVGThumb,
			})
		}
	}

	// Group Linkding bookmarks by day
	linkdingByDay := make(map[string][]models.BookmarkItem)
	for _, item := range exhaustItems["linkding"] {
		t, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			continue
		}
		t = t.In(loc)
		dateStr := t.Format("2006-01-02")
		favURL := ""
		if item.URL != "" {
			favURL = fmt.Sprintf("https://t2.gstatic.com/faviconV2?client=SOCIAL&type=FAVICON&fallback_opts=TYPE,SIZE,URL&url=%s&size=32", url.QueryEscape(item.URL))
		}
		notes := ""
		if n, ok := item.RawPayload["notes"].(string); ok && strings.TrimSpace(n) != "" {
			notes = strings.TrimSpace(n)
		}
		linkdingByDay[dateStr] = append(linkdingByDay[dateStr], models.BookmarkItem{
			Title:      item.Title,
			URL:        item.URL,
			Notes:      notes,
			FaviconURL: favURL,
			Tags:       item.Tags,
		})
	}
	for dateStr, items := range linkdingByDay {
		if bucket, exists := dayMap[dateStr]; exists && len(items) > 0 {
			maxShow := 3
			shown := items
			moreURL := ""
			moreLabel := ""
			if len(items) > maxShow {
				shown = items[:maxShow]
				moreURL = fmt.Sprintf("https://links.lmorchard.com/archive/%s/", strings.ReplaceAll(dateStr[:7], "-", "/"))
				moreLabel = fmt.Sprintf("+ %d more on links.lmorchard.com →", len(items)-maxShow)
			}
			bucket.Entries = append(bucket.Entries, models.Entry{
				Type:        "links",
				SourceLabel: "🔗 Linkding",
				Summary:     fmt.Sprintf("%d bookmark(s)", len(items)),
				Items:       shown,
				MoreURL:     moreURL,
				MoreLabel:   moreLabel,
			})
		}
	}

	// Group Mastodon toots by day
	mastodonByDay := make(map[string][]models.SocialItem)
	for _, item := range exhaustItems["mastodon"] {
		t, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			continue
		}
		t = t.In(loc)
		dateStr := t.Format("2006-01-02")

		social := buildSocialItem(item, t)
		if social.ContentHTML == "" && len(social.Photos) == 0 {
			continue
		}
		mastodonByDay[dateStr] = append(mastodonByDay[dateStr], social)
	}
	for dateStr, posts := range mastodonByDay {
		if bucket, exists := dayMap[dateStr]; exists && len(posts) > 0 {
			// Reverse posts so within each day they read forward-chronologically (earliest to latest)
			for i, j := 0, len(posts)-1; i < j; i, j = i+1, j-1 {
				posts[i], posts[j] = posts[j], posts[i]
			}
			bucket.Entries = append(bucket.Entries, models.Entry{
				Type:        "fediverse",
				SourceLabel: "🐘 Fediverse",
				Summary:     fmt.Sprintf("%d post(s)", len(posts)),
				Posts:       posts,
			})
		}
	}

	// Group GitHub events
	githubByDay := make(map[string][]RawItem)
	for _, item := range exhaustItems["github"] {
		t, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			continue
		}
		t = t.In(loc)
		dateStr := t.Format("2006-01-02")
		githubByDay[dateStr] = append(githubByDay[dateStr], item)
	}
	for dateStr, ghItems := range githubByDay {
		if bucket, exists := dayMap[dateStr]; exists && len(ghItems) > 0 {
			repoCounts := make(map[string]int)
			for _, it := range ghItems {
				r := ""
				if len(it.Tags) > 0 {
					r = it.Tags[0]
				}
				if r == "" {
					if repoMap, ok := it.RawPayload["repo"].(map[string]interface{}); ok {
						if name, ok := repoMap["Name"].(string); ok {
							r = name
						}
					}
				}
				if r == "" {
					r = "lmorchard"
				}
				repoCounts[r]++
			}

			var parts []string
			for repoName, count := range repoCounts {
				repoURL := fmt.Sprintf("https://github.com/%s", repoName)
				parts = append(parts, fmt.Sprintf("<a href=\"%s\">%s</a> (%d)", repoURL, repoName, count))
			}

			bucket.Entries = append(bucket.Entries, models.Entry{
				Type:        "github",
				SourceLabel: "🐙 GitHub",
				Summary:     fmt.Sprintf("%d contribution(s)", len(ghItems)),
				ContentHTML: fmt.Sprintf("Active on %s.", strings.Join(parts, ", ")),
				URL:         "https://github.com/lmorchard",
			})
		}
	}

	// Group Pocket Casts listens by day
	podcastsByDay := make(map[string][]models.PodcastItem)
	for _, item := range exhaustItems["pocketcasts"] {
		t, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			continue
		}
		t = t.In(loc)
		dateStr := t.Format("2006-01-02")

		podcastTitle, _ := item.Metadata["podcast"].(string)
		if podcastTitle == "" && len(item.Tags) > 0 {
			podcastTitle = item.Tags[0]
		}
		if podcastTitle == "" {
			if pt, ok := item.RawPayload["podcastTitle"].(string); ok && pt != "" {
				podcastTitle = pt
			}
		}
		if podcastTitle == "" && strings.Contains(item.Title, "NPR") {
			podcastTitle = "NPR News Now"
		}
		if podcastTitle == "" {
			podcastTitle = "Podcast"
		}
		durationSec, _ := item.Metadata["duration"].(float64)
		if durationSec == 0 {
			if dInt, ok := item.Metadata["duration"].(int); ok {
				durationSec = float64(dInt)
			}
		}

		// Sanitize private/subscription episode URLs (Patreon, SupportingCast, signed media URLs)
		episodeURL := item.URL
		isPrivate := isPrivatePodcastURL(episodeURL)
		if isPrivate {
			episodeURL = ""
		}

		podcastUUID, _ := item.Metadata["podcast_uuid"].(string)
		podcastURL := ""
		podcastImg := ""
		if podcastUUID != "" {
			if !isPrivate {
				podcastURL = fmt.Sprintf("https://pocketcasts.com/podcast/%s", podcastUUID)
			}
			podcastImg = fmt.Sprintf("https://static.pocketcasts.com/discover/images/400/%s.jpg", podcastUUID)
		}

		podcastsByDay[dateStr] = append(podcastsByDay[dateStr], models.PodcastItem{
			PodcastTitle: podcastTitle,
			PodcastURL:   podcastURL,
			PodcastImage: podcastImg,
			EpisodeTitle: item.Title,
			EpisodeURL:   episodeURL,
			Time:         t.Format("15:04 MST"),
			DurationMin:  int(durationSec) / 60,
		})
	}
	for dateStr, pods := range podcastsByDay {
		if bucket, exists := dayMap[dateStr]; exists && len(pods) > 0 {
			// Reverse podcasts so within each day they read forward-chronologically (earliest to latest)
			for i, j := 0, len(pods)-1; i < j; i, j = i+1, j-1 {
				pods[i], pods[j] = pods[j], pods[i]
			}
			bucket.Entries = append(bucket.Entries, models.Entry{
				Type:        "podcast",
				SourceLabel: "🎧 Pocket Casts",
				Summary:     fmt.Sprintf("%d episode(s)", len(pods)),
				Podcasts:    pods,
			})
		}
	}

	// Collect and sort dates newest first
	var sortedDates []string
	for d := range dayMap {
		sortedDates = append(sortedDates, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(sortedDates)))

	var finalDays []models.DayBucket
	for _, d := range sortedDates {
		bucket := dayMap[d]
		if len(bucket.Entries) > 0 {
			finalDays = append(finalDays, *bucket)
		}
	}

	store := models.VitalityStore{
		UpdatedAt: now.Format(time.RFC3339),
		Days:      finalDays,
	}

	outBytes, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error serializing vitality store: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(*outFile), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output dir: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(*outFile, outBytes, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", *outFile, err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated %s with %d active day(s).\n", *outFile, len(finalDays))
}

func fetchExhaust(days int) (map[string][]RawItem, error) {
	binPath := "me-to-markdown"
	candidates := []string{
		"me-to-markdown",
		"../me-to-markdown/bin/me-to-markdown",
		"./me-to-markdown/bin/me-to-markdown",
		"/home/lmorchard/.decafclaw/decafclaw/workspace/me-to-markdown/bin/me-to-markdown",
	}
	for _, c := range candidates {
		if p, err := exec.LookPath(c); err == nil {
			binPath = p
			break
		}
	}

	cmd := exec.Command(binPath, "export", "--format", "json", "--since", fmt.Sprintf("%dd", days))
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed running %s: %w", binPath, err)
	}
	var res map[string][]RawItem
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, err
	}
	return res, nil
}
func buildSocialItem(item RawItem, t time.Time) models.SocialItem {
	social := models.SocialItem{
		URL:  item.URL,
		Time: t.Format("15:04 MST"),
	}

	content := ""
	if reblog, ok := item.RawPayload["reblog"].(map[string]interface{}); ok && reblog != nil {
		social.BoostedBy = true
		if u, ok := reblog["url"].(string); ok && u != "" {
			social.URL = u
		}
		if c, ok := reblog["content"].(string); ok && c != "" {
			content = c
		}
		if acc, ok := reblog["account"].(map[string]interface{}); ok && acc != nil {
			display, _ := acc["display_name"].(string)
			acct, _ := acc["acct"].(string)
			authorURL, _ := acc["url"].(string)
			label := strings.TrimSpace(display)
			if label == "" {
				label = acct
			} else if acct != "" {
				label = fmt.Sprintf("%s (@%s)", label, acct)
			}
			social.BoostAuthor = label
			social.BoostAuthorURL = authorURL
		}
	}

	if content == "" {
		if rawContent, ok := item.RawPayload["content"].(string); ok && rawContent != "" {
			content = rawContent
		} else {
			content = item.Summary
		}
	}

	content = strings.TrimSpace(content)
	if content != "" && !strings.HasPrefix(content, "<p>") {
		content = fmt.Sprintf("<p>%s</p>", content)
	}
	social.ContentHTML = content

	for _, m := range item.Media {
		if m.URL == "" && m.PreviewURL == "" {
			continue
		}
		switch m.Type {
		case "image":
			thumb := m.PreviewURL
			if thumb == "" {
				thumb = m.URL
			}
			linkURL := m.URL
			if linkURL == "" {
				linkURL = thumb
			}
			alt := html.EscapeString(m.Description)
			social.Photos = append(social.Photos, models.PhotoItem{
				URL:        linkURL,
				PreviewURL: thumb,
				Type:       m.Type,
				Alt:        m.Description,
				SVG:        fmt.Sprintf("<img class=\"photo-thumb\" src=\"%s\" alt=\"%s\" loading=\"lazy\" />", html.EscapeString(thumb), alt),
			})
		case "gifv", "video":
			videoURL := m.URL
			if videoURL == "" {
				continue
			}
			attrs := "autoplay loop muted playsinline"
			if m.Type == "video" {
				attrs = "controls playsinline preload=\"metadata\""
			}
			posterAttr := ""
			if m.PreviewURL != "" {
				posterAttr = fmt.Sprintf(" poster=\"%s\"", html.EscapeString(m.PreviewURL))
			}
			ariaAttr := ""
			if m.Description != "" {
				ariaAttr = fmt.Sprintf(" aria-label=\"%s\"", html.EscapeString(m.Description))
			}
			social.Photos = append(social.Photos, models.PhotoItem{
				URL:        videoURL,
				PreviewURL: m.PreviewURL,
				Type:       m.Type,
				Alt:        m.Description,
				SVG:        fmt.Sprintf("<video class=\"photo-thumb\" src=\"%s\"%s%s %s></video>", html.EscapeString(videoURL), posterAttr, ariaAttr, attrs),
			})
		}
	}

	return social
}

type BlogItem struct {
	Title      string
	URL        string
	Date       time.Time
	Excerpt    string
	CoverImage string
	SVGThumb   string
}

func isPrivatePodcastURL(rawURL string) bool {
	low := strings.ToLower(rawURL)
	privatePatterns := []string{
		"supportingcast.fm",
		"patreon.com",
		"patreonusercontent.com",
		"acast.com/private",
		"supercast.com",
	}
	for _, p := range privatePatterns {
		if strings.Contains(low, p) {
			return true
		}
	}
	return false
}

func fetchBlogPosts(rssURL string, cutoff time.Time) ([]BlogItem, error) {
	resp, err := http.Get(rssURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var feed BlogRSS
	if err := xml.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, err
	}

	var results []BlogItem
	for _, it := range feed.Channel.Items {
		t, err := time.Parse(time.RFC1123Z, it.PubDate)
		if err != nil {
			t, _ = time.Parse(time.RFC1123, it.PubDate)
		}
		if t.Before(cutoff) {
			continue
		}

		desc := it.Description

		// Extract first image if present before or after more
		coverImg := ""
		if imgStart := strings.Index(desc, "<img"); imgStart != -1 {
			if srcStart := strings.Index(desc[imgStart:], "src=\""); srcStart != -1 {
				srcSub := desc[imgStart+srcStart+5:]
				if srcEnd := strings.Index(srcSub, "\""); srcEnd != -1 {
					coverImg = srcSub[:srcEnd]
				}
			}
		}

		// Extract clean text snippet for excerpt
		desc = strings.ReplaceAll(desc, "<p>", "")
		desc = strings.ReplaceAll(desc, "</p>", " ")
		if idx := strings.Index(desc, "<!--more-->"); idx != -1 {
			desc = desc[:idx]
		}
		desc = strings.TrimSpace(desc)
		if len(desc) > 200 {
			desc = desc[:197] + "..."
		}

		results = append(results, BlogItem{
			Title:      it.Title,
			URL:        it.Link,
			Date:       t,
			Excerpt:    desc,
			CoverImage: coverImg,
		})
	}
	return results, nil
}
