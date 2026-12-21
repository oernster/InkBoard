package nws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"inkboard/internal/domain"
)

// alerts has the shape measured from api.weather.gov on 2026-12-21: a
// Severe watch, an exercise to be left out and a Minor advisory.
const alerts = `{"features":[
 {"properties":{"event":"Extreme Cold Watch","severity":"Severe","status":"Actual","headline":"Extreme Cold Watch issued December 21"}},
 {"properties":{"event":"Test Message","severity":"Unknown","status":"Exercise"}},
 {"properties":{"event":"Wind Advisory","severity":"Minor","status":"Actual"}}]}`

// TestWarningsReadsEachActualAlert asks for the point with the headers the
// service wants and reads the two actual alerts, coloured by severity.
func TestWarningsReadsEachActualAlert(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("point"); got != "40.7484,-73.9967" {
			t.Errorf("point %q", got)
		}
		if r.Header.Get("User-Agent") != "Sample App" || r.Header.Get("Accept") != geoJSON {
			t.Errorf("headers %v", r.Header)
		}
		_, _ = w.Write([]byte(alerts))
	}))
	defer srv.Close()
	ws, err := New(srv.Client(), srv.URL, "Sample App").Warnings(context.Background(), domain.Settings{Latitude: 40.7484, Longitude: -73.9967})
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Warning{{Level: domain.WarningAmber, Title: "Extreme Cold Watch"}, {Level: domain.WarningYellow, Title: "Wind Advisory"}}
	if len(ws) != len(want) || ws[0] != want[0] || ws[1] != want[1] {
		t.Errorf("got %+v, want %+v", ws, want)
	}
}

// TestNoAlertsIsAnEmptyListAndAFailureAnError checks both ends.
func TestNoAlertsIsAnEmptyListAndAFailureAnError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("point") == "0.0000,0.0000" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"features":[]}`))
	}))
	defer srv.Close()
	n := New(srv.Client(), srv.URL, "Sample App")
	ws, err := n.Warnings(context.Background(), domain.Settings{Latitude: 1, Longitude: 1})
	if err != nil || ws == nil || len(ws) != 0 {
		t.Errorf("none: %v, %v", ws, err)
	}
	if _, err := n.Warnings(context.Background(), domain.Settings{}); err == nil {
		t.Error("a refused request read as no alerts")
	}
}
