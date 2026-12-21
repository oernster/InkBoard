package application

import (
	"context"
	"fmt"

	"remarkablepro-display/internal/domain"
)

// StoryView is one story's page, already worded (FR-034). Note is empty when
// the full text is shown; otherwise it says what is shown instead and why.
type StoryView struct {
	Title      string
	Published  string
	Paragraphs []string
	Note       string
}

// Wording of the story page's notes (FR-037).
const (
	StoryFetching  = "Fetching the full text"
	NoFullText     = "The full text could not be read: "
	reasonNoLink   = "the headline has no web link"
	reasonNoText   = "the page holds no article text"
	reasonNoFetch  = "the page could not be fetched"
	publishedStamp = clockFormat + ", " + dateFormat
)

// StoryWaiting is the page shown while the full text is fetched: the feed's
// summary under a note saying the rest is on its way.
func StoryWaiting(s domain.Settings, h domain.Headline) StoryView {
	return summary(s, h, StoryFetching)
}

// ComposeStory fetches the story's text. When there is none to show it
// falls back to the feed's summary with the reason (FR-037). The error is the
// fetch failure for the log; nil otherwise.
func ComposeStory(ctx context.Context, src ArticleSource, s domain.Settings, h domain.Headline) (StoryView, error) {
	if !domain.IsWebLink(h.Link) {
		return summary(s, h, NoFullText+reasonNoLink), nil
	}
	paragraphs, err := src.Article(ctx, h.Link)
	if err != nil {
		return summary(s, h, NoFullText+reasonNoFetch), fmt.Errorf("story %s: %w", h.Link, err)
	}
	if len(paragraphs) == 0 {
		return summary(s, h, NoFullText+reasonNoText), nil
	}
	v := summary(s, h, "")
	v.Paragraphs = paragraphs
	return v, nil
}

func summary(s domain.Settings, h domain.Headline, note string) StoryView {
	v := StoryView{Title: h.Title, Note: note}
	if !h.Published.IsZero() {
		v.Published = s.Local(h.Published).Format(publishedStamp)
	}
	if h.Description != "" {
		v.Paragraphs = []string{h.Description}
	}
	return v
}
