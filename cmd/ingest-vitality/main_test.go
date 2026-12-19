package main

import (
	"strings"
	"testing"
	"time"
)

func TestBuildSocialItemBoost(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatalf("load tz: %v", err)
	}
	ts := time.Date(2026, 12, 19, 0, 28, 37, 0, time.UTC).In(loc)

	item := RawItem{
		ID:        "mastodon:117810142758922160",
		Timestamp: "2026-12-19T00:28:37.782Z",
		URL:       "https://masto.hackers.town/users/lmorchard/statuses/117810142758922160/activity",
		Media: []MediaItem{
			{
				Type:        "gifv",
				URL:         "https://cdn.example.com/anim.mp4",
				PreviewURL:  "https://cdn.example.com/thumb.png",
				Description: `Turtle "robot" animation`,
			},
		},
		RawPayload: map[string]interface{}{
			"content": "",
			"reblog": map[string]interface{}{
				"url":     "https://gts.lmorchard.com/@logotron/statuses/01MA5TZMX38P5Q6XAV2G220KEF",
				"content": "<p>I ran your #logo program!</p>",
				"account": map[string]interface{}{
					"display_name": "LogoTron",
					"acct":         "logotron@lmorchard.com",
					"url":          "https://gts.lmorchard.com/@logotron",
				},
			},
		},
	}

	got := buildSocialItem(item, ts)

	if !got.BoostedBy {
		t.Fatalf("expected BoostedBy=true")
	}
	if got.BoostAuthor != "LogoTron (@logotron@lmorchard.com)" {
		t.Fatalf("unexpected BoostAuthor: %q", got.BoostAuthor)
	}
	if got.BoostAuthorURL != "https://gts.lmorchard.com/@logotron" {
		t.Fatalf("unexpected BoostAuthorURL: %q", got.BoostAuthorURL)
	}
	if got.URL != "https://gts.lmorchard.com/@logotron/statuses/01MA5TZMX38P5Q6XAV2G220KEF" {
		t.Fatalf("expected reblog URL, got %q", got.URL)
	}
	if got.ContentHTML != "<p>I ran your #logo program!</p>" {
		t.Fatalf("unexpected ContentHTML: %q", got.ContentHTML)
	}
	if got.Time != "16:28 PST" {
		t.Fatalf("expected Pacific time 16:28 PST, got %q", got.Time)
	}
	if len(got.Photos) != 1 || got.Photos[0].URL != "https://cdn.example.com/anim.mp4" {
		t.Fatalf("expected gifv mp4 URL, got %+v", got.Photos)
	}
	if got.Photos[0].Type != "gifv" || !strings.Contains(got.Photos[0].SVG, "<video ") || !strings.Contains(got.Photos[0].SVG, "autoplay loop muted playsinline") {
		t.Fatalf("expected inline autoplay looping <video> for gifv, got %+v", got.Photos[0])
	}
}

func TestBuildSocialItemOriginalPost(t *testing.T) {
	loc, _ := time.LoadLocation("America/Los_Angeles")
	ts := time.Date(2026, 12, 19, 0, 44, 20, 0, time.UTC).In(loc)

	item := RawItem{
		URL: "https://masto.hackers.town/@lmorchard/117810204549148834",
		RawPayload: map[string]interface{}{
			"content": "<p>should be fixed now</p>",
		},
	}

	got := buildSocialItem(item, ts)

	if got.BoostedBy {
		t.Fatalf("expected BoostedBy=false")
	}
	if got.ContentHTML != "<p>should be fixed now</p>" {
		t.Fatalf("unexpected ContentHTML: %q", got.ContentHTML)
	}
	if got.Time != "16:44 PST" {
		t.Fatalf("expected 16:44 PST, got %q", got.Time)
	}
}
