package handlers

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/qmranik/rss-aggregator-backend/helper"
	"github.com/qmranik/rss-aggregator-backend/internal/briefing"
	"github.com/qmranik/rss-aggregator-backend/internal/database"
)

// HandlerBriefingGet returns a read-only digest of the authenticated user's posts.
func (cfg *ApiConfig) HandlerBriefingGet(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := cfg.DB.GetPostsForUser(r.Context(), database.GetPostsForUserParams{UserID: user.ID, Limit: 1000})
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "Couldn't get posts for briefing")
		return
	}

	feeds, err := cfg.DB.GetFeeds(r.Context())
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "Couldn't get feeds for briefing")
		return
	}
	feedNames := make(map[uuid.UUID]string, len(feeds))
	for _, feed := range feeds {
		feedNames[feed.ID] = feed.Name
	}

	items := make([]briefing.Item, 0, len(posts))
	for _, post := range posts {
		if !post.PublishedAt.Valid {
			continue
		}
		text := ""
		if post.Description.Valid {
			text = post.Description.String
		}
		items = append(items, briefing.Item{
			FeedID: post.FeedID, FeedName: feedNames[post.FeedID], Title: post.Title,
			Text: text, URL: post.Url, PublishedAt: post.PublishedAt.Time,
		})
	}

	summarizer := cfg.BriefingSummarizer
	if summarizer == nil {
		summarizer = briefing.ExtractiveSummarizer{}
	}
	result := briefing.Build(r.Context(), items, time.Now().Add(-24*time.Hour), summarizer)
	helper.RespondWithJSON(w, http.StatusOK, result)
}
