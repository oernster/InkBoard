// Package feeds reads RSS 2.0 feeds: the news feed in use and Met Office
// regional weather warnings share one parser.
package feeds

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"remarkablepro-display/internal/domain"
)

// Default endpoints; tests substitute an httptest server.
const (
	BBCTopStoriesURL  = "https://feeds.bbci.co.uk/news/rss.xml"
	MetOfficeRegional = "https://www.metoffice.gov.uk/public/data/PWSCache/WarningsRSS/Region/"
	// MaxBody caps a feed before it is parsed; the BBC feed is about 26 KB.
	MaxBody = 2 << 20
)

// ErrMalformed reports a document that is not an RSS feed.
var ErrMalformed = errors.New("malformed RSS feed")

type rssItem struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Link        string `xml:"link"`
}

type rssDoc struct {
	XMLName xml.Name  `xml:"rss"`
	Items   []rssItem `xml:"channel>item"`
}

func fetch(ctx context.Context, client *http.Client, url string) ([]rssItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed %s: HTTP %d", url, resp.StatusCode)
	}
	var doc rssDoc
	if err := xml.NewDecoder(io.LimitReader(resp.Body, MaxBody)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return doc.Items, nil
}

// News implements the application's NewsSource for any RSS 2.0 feed.
type News struct{ client *http.Client }

// NewNews builds the news source.
func NewNews(client *http.Client) News { return News{client: client} }

// Headlines returns every item of the feed at url with a title; an
// unreadable date is left zero.
func (n News) Headlines(ctx context.Context, url string) ([]domain.Headline, error) {
	items, err := fetch(ctx, n.client, url)
	if err != nil {
		return nil, err
	}
	out := []domain.Headline{}
	for _, it := range items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		out = append(out, domain.Headline{
			Title: title, Description: strings.TrimSpace(it.Description), Published: parseDate(it.PubDate),
			Link: strings.TrimSpace(it.Link),
		})
	}
	return out, nil
}

func parseDate(s string) time.Time {
	for _, layout := range []string{time.RFC1123, time.RFC1123Z} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// MetOffice implements the application's WarningSource.
type MetOffice struct {
	client *http.Client
	base   string
}

// NewMetOffice builds the warning source; base ends with the path before the
// region code.
func NewMetOffice(client *http.Client, base string) MetOffice {
	return MetOffice{client: client, base: base}
}

// Warnings returns the region's active warnings; an empty channel is none.
func (m MetOffice) Warnings(ctx context.Context, region string) ([]domain.Warning, error) {
	items, err := fetch(ctx, m.client, m.base+region)
	if err != nil {
		return nil, err
	}
	out := []domain.Warning{}
	for _, it := range items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		out = append(out, domain.Warning{Level: domain.WarningLevelFromTitle(title), Title: title})
	}
	return out, nil
}
