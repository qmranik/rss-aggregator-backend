package briefing

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeSummarizer struct {
	called [][]Item
	err    error
}

func (f *fakeSummarizer) Summarize(_ context.Context, _ string, items []Item) (string, error) {
	f.called = append(f.called, append([]Item(nil), items...))
	if f.err != nil {
		return "", f.err
	}
	return "summarized", nil
}

func TestBuild(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	feedA, feedB := uuid.New(), uuid.New()
	item := func(feedID uuid.UUID, feedName, title, text string, published time.Time) Item {
		return Item{FeedID: feedID, FeedName: feedName, Title: title, Text: text, PublishedAt: published}
	}

	tests := []struct {
		name       string
		items      []Item
		since      time.Time
		summarizer Summarizer
		wantFeeds  []uuid.UUID
		wantItems  int
		degraded   bool
		wantText   int
	}{
		{
			name: "groups items by feed and excludes items before since",
			items: []Item{
				item(feedA, "A", "one", "one", now),
				item(feedB, "B", "two", "two", now),
				item(feedA, "A", "three", "three", now.Add(-time.Hour)),
				item(feedA, "A", "old", "old", now.Add(-25*time.Hour)),
			},
			since: now.Add(-24 * time.Hour), summarizer: &fakeSummarizer{},
			wantFeeds: []uuid.UUID{feedA, feedB}, wantItems: 3,
		},
		{
			name: "caps briefing at twenty items",
			items: func() []Item {
				items := make([]Item, 21)
				for i := range items {
					items[i] = item(feedA, "A", "title", "post", now)
				}
				return items
			}(),
			since: now.Add(-24 * time.Hour), summarizer: &fakeSummarizer{},
			wantFeeds: []uuid.UUID{feedA}, wantItems: MaxItems,
		},
		{
			name:  "summary error uses extractive fallback",
			items: []Item{item(feedA, "A", "title", "First sentence. Second sentence.", now)},
			since: now.Add(-24 * time.Hour), summarizer: &fakeSummarizer{err: errors.New("failed")},
			wantFeeds: []uuid.UUID{feedA}, wantItems: 1, degraded: true,
		},
		{
			name:  "truncates text before summarization",
			items: []Item{item(feedA, "A", "title", strings.Repeat("x", MaxTextLength+37), now)},
			since: now.Add(-24 * time.Hour), summarizer: &fakeSummarizer{},
			wantFeeds: []uuid.UUID{feedA}, wantItems: 1, wantText: MaxTextLength,
		},
		{
			name:  "empty input returns empty sections",
			items: []Item{}, since: now.Add(-24 * time.Hour), summarizer: &fakeSummarizer{},
			wantFeeds: []uuid.UUID{}, wantItems: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Build(context.Background(), tt.items, tt.since, tt.summarizer)
			if len(got.Sections) != len(tt.wantFeeds) {
				t.Fatalf("got %d sections, want %d", len(got.Sections), len(tt.wantFeeds))
			}
			var count int
			for i, section := range got.Sections {
				if section.FeedID != tt.wantFeeds[i] {
					t.Errorf("section %d feed = %s, want %s", i, section.FeedID, tt.wantFeeds[i])
				}
				count += len(section.Items)
				if section.Degraded != tt.degraded {
					t.Errorf("section %d degraded = %v, want %v", i, section.Degraded, tt.degraded)
				}
				if tt.degraded && section.Summary != "First sentence." {
					t.Errorf("fallback summary = %q", section.Summary)
				}
				if tt.wantText != 0 && len([]rune(section.Items[0].Text)) != tt.wantText {
					t.Errorf("summarized text length = %d, want %d", len([]rune(section.Items[0].Text)), tt.wantText)
				}
			}
			if count != tt.wantItems {
				t.Errorf("got %d items, want %d", count, tt.wantItems)
			}
			if got.Sections == nil {
				t.Errorf("sections is nil, want empty array or populated sections")
			}
		})
	}
}
