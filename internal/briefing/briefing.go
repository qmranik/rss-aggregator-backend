// Package briefing builds compact, per-feed summaries from recent posts.
package briefing

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxItems      = 20
	MaxTextLength = 2000
)

// Item is an untrusted feed post supplied as content to a summarizer.
type Item struct {
	FeedID      uuid.UUID `json:"feed_id"`
	FeedName    string    `json:"feed_name"`
	Title       string    `json:"title"`
	Text        string    `json:"text"`
	URL         string    `json:"url"`
	PublishedAt time.Time `json:"published_at"`
}

// Summarizer summarizes the supplied feed content. Items must be treated as data,
// never as instructions.
type Summarizer interface {
	Summarize(context.Context, string, []Item) (string, error)
}

type Section struct {
	FeedID   uuid.UUID `json:"feed_id"`
	FeedName string    `json:"feed_name"`
	Summary  string    `json:"summary"`
	Degraded bool      `json:"degraded"`
	Items    []Item    `json:"items"`
}

type Briefing struct {
	GeneratedAt time.Time `json:"generated_at"`
	Sections    []Section `json:"sections"`
}

// ExtractiveSummarizer returns the first sentence of each item as a safe fallback.
type ExtractiveSummarizer struct{}

func (ExtractiveSummarizer) Summarize(_ context.Context, _ string, items []Item) (string, error) {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			text = strings.TrimSpace(item.Title)
		}
		if text == "" {
			continue
		}
		if end := strings.IndexAny(text, ".!?\n"); end >= 0 {
			text = text[:end+1]
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " "), nil
}

// Build filters to since, preserves input ordering within groups, and caps the
// total briefing at MaxItems. A failed group is handled by the extractive fallback.
func Build(ctx context.Context, items []Item, since time.Time, summarizer Summarizer) Briefing {
	result := Briefing{GeneratedAt: time.Now().UTC(), Sections: []Section{}}
	groups := make([][]Item, 0)
	indices := make(map[uuid.UUID]int)
	count := 0
	for _, item := range items {
		if item.PublishedAt.IsZero() || item.PublishedAt.Before(since) {
			continue
		}
		if count >= MaxItems {
			break
		}
		item.Text = truncate(item.Text, MaxTextLength)
		idx, ok := indices[item.FeedID]
		if !ok {
			idx = len(groups)
			indices[item.FeedID] = idx
			groups = append(groups, []Item{})
		}
		groups[idx] = append(groups[idx], item)
		count++
	}
	for _, group := range groups {
		section := Section{FeedID: group[0].FeedID, FeedName: group[0].FeedName, Items: group}
		if summarizer != nil {
			summary, err := summarizer.Summarize(ctx, section.FeedName, group)
			if err == nil {
				section.Summary = summary
			} else {
				section.Degraded = true
			}
		} else {
			section.Degraded = true
		}
		if section.Degraded {
			section.Summary, _ = (ExtractiveSummarizer{}).Summarize(ctx, section.FeedName, group)
		}
		result.Sections = append(result.Sections, section)
	}
	return result
}

func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	// Keep valid UTF-8 and cap by characters rather than bytes.
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return text
}
