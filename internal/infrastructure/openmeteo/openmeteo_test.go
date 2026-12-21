package openmeteo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"remarkablepro-display/internal/domain"
)

func settings(t *testing.T) domain.Settings {
	t.Helper()
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatalf("zone: %v", err)
	}
	return domain.Settings{Latitude: 51.5074, Longitude: -0.1278, Zone: zone}
}

// serve answers every request with a recorded file and remembers the query.
func serve(t *testing.T, status int, body string) (*httptest.Server, *string) {
	t.Helper()
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &query
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return string(b)
}

func TestWeatherParsesARecordedResponse(t *testing.T) {
	t.Parallel()
	srv, query := serve(t, http.StatusOK, fixture(t, "forecast.json"))
	w, err := New(srv.Client(), srv.URL, srv.URL).Weather(context.Background(), settings(t))
	if err != nil {
		t.Fatalf("Weather: %v", err)
	}
	for _, want := range []string{"timeformat=unixtime", "wind_speed_unit=kmh", "timezone=Europe%2FLondon", "moon_phase", "latitude=51.5074"} {
		if !strings.Contains(*query, want) {
			t.Errorf("query %q lacks %q", *query, want)
		}
	}
	// Values read from the recorded file (2026-12-21, central London).
	if w.Current.TemperatureC != 7.2 || w.Current.Code != 3 || w.Current.IsDay || w.Current.WindFromDegrees != 319 {
		t.Errorf("current %+v", w.Current)
	}
	if len(w.Hours) != 168 || len(w.Days) != 7 {
		t.Fatalf("hours %d days %d", len(w.Hours), len(w.Days))
	}
	if got := w.Days[0].Date.Format(time.RFC3339); got != "2026-12-21T00:00:00Z" {
		t.Errorf("first day %s", got)
	}
	if got := w.Days[0].Sunrise.Format("15:04"); got != "08:03" {
		t.Errorf("sunrise %s", got)
	}
	if w.Days[0].MoonPhase != 0.4 || w.Days[0].UVMax != 0.15 {
		t.Errorf("day %+v", w.Days[0])
	}
}

func TestWeatherRejectsMismatchedArrays(t *testing.T) {
	t.Parallel()
	body := `{"current":{"time":1},"hourly":{"time":[1,2],"temperature_2m":[1],"precipitation_probability":[1,2]},"daily":{}}`
	srv, _ := serve(t, http.StatusOK, body)
	_, err := New(srv.Client(), srv.URL, srv.URL).Weather(context.Background(), settings(t))
	if !errors.Is(err, ErrMalformed) {
		t.Errorf("err = %v, want ErrMalformed", err)
	}
}

func TestWeatherToleratesNullRainAndUV(t *testing.T) {
	t.Parallel()
	body := `{"current":{"time":1},"hourly":{"time":[1],"temperature_2m":[5],"precipitation_probability":[null]},
	"daily":{"time":[1],"weather_code":[0],"temperature_2m_max":[1],"temperature_2m_min":[0],"sunrise":[1],"sunset":[2],"uv_index_max":[null],"moon_phase":[0.1]}}`
	srv, _ := serve(t, http.StatusOK, body)
	w, err := New(srv.Client(), srv.URL, srv.URL).Weather(context.Background(), settings(t))
	if err != nil || w.Hours[0].RainChancePercent != 0 || w.Days[0].UVMax != 0 {
		t.Errorf("w %+v err %v", w, err)
	}
}

func TestAirParsesARecordedResponse(t *testing.T) {
	t.Parallel()
	srv, query := serve(t, http.StatusOK, fixture(t, "air.json"))
	a, err := New(srv.Client(), srv.URL, srv.URL).Air(context.Background(), settings(t))
	if err != nil {
		t.Fatalf("Air: %v", err)
	}
	if !strings.Contains(*query, "european_aqi") {
		t.Errorf("query %q", *query)
	}
	if a.EAQI != 24 || a.PM25 != 3.9 || a.PM10 != 5.2 || a.NitrogenDioxide != 12.7 || a.SulphurDioxide != 1.3 {
		t.Errorf("air %+v", a)
	}
}

func TestAirWithoutCurrentIsMalformed(t *testing.T) {
	t.Parallel()
	srv, _ := serve(t, http.StatusOK, `{}`)
	if _, err := New(srv.Client(), srv.URL, srv.URL).Air(context.Background(), settings(t)); !errors.Is(err, ErrMalformed) {
		t.Errorf("err = %v", err)
	}
}

func TestFailuresAreReportedNotPanicked(t *testing.T) {
	t.Parallel()
	srv, _ := serve(t, http.StatusBadRequest, `{"error":true}`)
	c := New(srv.Client(), srv.URL, srv.URL)
	if _, err := c.Weather(context.Background(), settings(t)); err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("status error = %v", err)
	}
	if _, err := c.Air(context.Background(), settings(t)); err == nil {
		t.Error("air status error not reported")
	}
	bad, _ := serve(t, http.StatusOK, `not json`)
	if _, err := New(bad.Client(), bad.URL, bad.URL).Weather(context.Background(), settings(t)); !errors.Is(err, ErrMalformed) {
		t.Errorf("bad json err = %v", err)
	}
	if _, err := New(http.DefaultClient, "http://127.0.0.1:1", "").Weather(context.Background(), settings(t)); err == nil {
		t.Error("unreachable server not reported")
	}
	if _, err := New(http.DefaultClient, "::bad url", "").Weather(context.Background(), settings(t)); err == nil {
		t.Error("bad URL not reported")
	}
}
