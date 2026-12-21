package metoffice

import (
	"context"
	"inkboard/internal/domain"
	"net/http"
	"testing"

	"remarkablepro-common/testkit"
)

// Synthetic documents with the structure observed in the live feed on
// 2026-12-21; no real warning text is stored here.
const warningsDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Met Office warnings for a region</title>
<item><title>Yellow warning of ice affecting Sample Region</title><description>valid from 0500</description></item>
<item><title>Amber warning of wind affecting Sample Region</title></item>
<item><title></title></item>
</channel></rss>`

const emptyWarningsDoc = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Met Office warnings for a region</title><language>en-gb</language></channel></rss>`

func TestWarnings(t *testing.T) {
	t.Parallel()
	srv, asked := testkit.Serve(t, http.StatusOK, warningsDoc)
	ws, err := New(srv.Client(), srv.URL+"/Region/").Warnings(context.Background(), domain.Settings{WarningRegion: "se"})
	if err != nil {
		t.Fatalf("Warnings: %v", err)
	}
	if asked.Path != "/Region/se" {
		t.Errorf("path %q", asked.Path)
	}
	if len(ws) != 2 || ws[0].Level != 1 || ws[1].Level != 2 {
		t.Errorf("warnings %+v", ws)
	}
}

func TestAnEmptyChannelIsNoWarnings(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusOK, emptyWarningsDoc)
	ws, err := New(srv.Client(), srv.URL+"/").Warnings(context.Background(), domain.Settings{WarningRegion: "se"})
	if err != nil || ws == nil || len(ws) != 0 {
		t.Errorf("ws %v err %v; want an empty, non-nil slice", ws, err)
	}
}

func TestAFailedFetchIsReported(t *testing.T) {
	t.Parallel()
	notFound, _ := testkit.Serve(t, http.StatusNotFound, "")
	if _, err := New(notFound.Client(), notFound.URL+"/").Warnings(context.Background(), domain.Settings{WarningRegion: "se"}); err == nil {
		t.Error("warnings 404 not reported")
	}
}
