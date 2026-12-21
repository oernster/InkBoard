package feeds

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Synthetic documents with the structure observed in the live feeds on
// 2026-12-21; no real headline or warning text is stored here.
const bbcDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:media="http://search.yahoo.com/mrss/" version="2.0"><channel><title><![CDATA[BBC News]]></title>
<item><title><![CDATA[First sample headline]]></title><description><![CDATA[First description.]]></description>
<link>https://example.com/a</link><guid isPermaLink="false">https://example.com/a#1</guid>
<pubDate>Sun, 20 Dec 2026 22:19:15 GMT</pubDate><media:thumbnail width="240" height="135" url="https://example.com/a.jpg"/></item>
<item><title><![CDATA[  ]]></title><description>untitled items are skipped</description></item>
<item><title>Second sample headline</title><description>Second.</description><pubDate>not a date</pubDate></item>
</channel></rss>`

const warningsDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Met Office warnings for a region</title>
<item><title>Yellow warning of ice affecting Sample Region</title><description>valid from 0500</description></item>
<item><title>Amber warning of wind affecting Sample Region</title></item>
<item><title></title></item>
</channel></rss>`

const emptyWarningsDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Met Office warnings for a region</title><language>en-gb</language></channel></rss>`

func serve(t *testing.T, status int, body string) (*httptest.Server, *string) {
	t.Helper()
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &path
}

func TestNewsHeadlines(t *testing.T) {
	t.Parallel()
	srv, _ := serve(t, http.StatusOK, bbcDoc)
	hs, err := NewNews(srv.Client()).Headlines(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Headlines: %v", err)
	}
	if len(hs) != 2 || hs[0].Title != "First sample headline" || hs[0].Description != "First description." || hs[0].Link != "https://example.com/a" {
		t.Fatalf("headlines %+v", hs)
	}
	if got := hs[0].Published.Format("2006-01-02 15:04:05"); got != "2026-12-20 22:19:15" {
		t.Errorf("published %s", got)
	}
	if !hs[1].Published.IsZero() {
		t.Errorf("unreadable date must be zero, got %v", hs[1].Published)
	}
}

func TestParseDateAcceptsNumericZone(t *testing.T) {
	t.Parallel()
	if got := parseDate("Mon, 21 Dec 2026 10:00:00 +0100").Format("15:04"); got != "09:00" {
		t.Errorf("got %s", got)
	}
}

func TestMetOfficeWarnings(t *testing.T) {
	t.Parallel()
	srv, path := serve(t, http.StatusOK, warningsDoc)
	ws, err := NewMetOffice(srv.Client(), srv.URL+"/Region/").Warnings(context.Background(), "se")
	if err != nil {
		t.Fatalf("Warnings: %v", err)
	}
	if *path != "/Region/se" {
		t.Errorf("path %q", *path)
	}
	if len(ws) != 2 || ws[0].Level != 1 || ws[1].Level != 2 {
		t.Errorf("warnings %+v", ws)
	}
}

func TestMetOfficeEmptyChannelIsNoWarnings(t *testing.T) {
	t.Parallel()
	srv, _ := serve(t, http.StatusOK, emptyWarningsDoc)
	ws, err := NewMetOffice(srv.Client(), srv.URL+"/").Warnings(context.Background(), "se")
	if err != nil || ws == nil || len(ws) != 0 {
		t.Errorf("ws %v err %v; want an empty, non-nil slice", ws, err)
	}
}

func TestFeedFailures(t *testing.T) {
	t.Parallel()
	notFound, _ := serve(t, http.StatusNotFound, "")
	if _, err := NewNews(notFound.Client()).Headlines(context.Background(), notFound.URL); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("404 err = %v", err)
	}
	if _, err := NewMetOffice(notFound.Client(), notFound.URL+"/").Warnings(context.Background(), "se"); err == nil {
		t.Error("warnings 404 not reported")
	}
	html, _ := serve(t, http.StatusOK, "<html><body>not a feed</body></html>")
	if _, err := NewNews(html.Client()).Headlines(context.Background(), html.URL); !errors.Is(err, ErrMalformed) {
		t.Errorf("html err = %v", err)
	}
	if _, err := NewNews(http.DefaultClient).Headlines(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Error("unreachable server not reported")
	}
	if _, err := NewNews(http.DefaultClient).Headlines(context.Background(), "::bad"); err == nil {
		t.Error("bad URL not reported")
	}
}
