// Command place finds where the dashboard is, on a computer, then writes it
// into a settings file: from a postcode with its country, a place name or
// coordinates (FR-049 to FR-053). It writes the coordinates, the place's
// name, its time zone and where its warnings come from; every other key is
// kept. Nothing is written unless the lookup succeeds.
//
//	go run ./cmd/place -settings settings.json -country gb -postcode "<postcode>"
//	go run ./cmd/place -settings settings.json -country us -postcode 10001
//	go run ./cmd/place -settings settings.json -name Paris -pick 1
//	go run ./cmd/place -settings settings.json -lat 48.85 -lon 2.35 -label Paris
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"

	"inkboard/internal/application"
	"inkboard/internal/application/place"
	"inkboard/internal/infrastructure/filestore"
	"inkboard/internal/infrastructure/openmeteo"
	"inkboard/internal/infrastructure/postcodesio"
	"inkboard/internal/infrastructure/zippopotam"

	"remarkablepro-common/infrastructure/feeds"
)

func main() {
	settingsPath := flag.String("settings", "", "the settings file to write the place into")
	var q place.Query
	flag.StringVar(&q.Country, "country", "", "the postcode's country, such as gb, us or de; with coordinates, gb or us for warnings")
	flag.StringVar(&q.Postcode, "postcode", "", "a postcode, with -country")
	flag.StringVar(&q.Name, "name", "", "a place's name, such as a town")
	flag.Float64Var(&q.Latitude, "lat", 0, "a latitude, with -lon and -label")
	flag.Float64Var(&q.Longitude, "lon", 0, "a longitude, with -lat and -label")
	flag.IntVar(&q.Pick, "pick", 0, "which match to take when several are listed, counted from one")
	flag.StringVar(&q.Label, "label", "", "the name shown on the dashboard, in place of the one found")
	flag.StringVar(&q.Region, "region", "", "the Met Office warnings region, needed for a Scottish place")
	flag.Parse()
	given := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["lat"] != given["lon"] {
		fail(errors.New("give -lat with -lon"))
	}
	q.HasCoordinates = given["lat"]
	if *settingsPath == "" {
		fail(errors.New("-settings is required"))
	}
	if err := run(context.Background(), os.Stdout, *settingsPath, q); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func run(ctx context.Context, out io.Writer, settingsPath string, q place.Query) error {
	client := &http.Client{Timeout: application.SourceTimeout}
	weather := openmeteo.New(client, openmeteo.ForecastURL, openmeteo.AirURL)
	names := openmeteo.NewPlaces(weather, openmeteo.GeocodingURL)
	svc := place.Services{
		UK:    postcodesio.New(client, postcodesio.BaseURL),
		World: zippopotam.New(client, zippopotam.BaseURL),
		Names: names,
		Zones: names,
	}
	p, found, err := place.Find(ctx, svc, q)
	if errors.Is(err, place.ErrSeveral) || errors.Is(err, place.ErrPick) {
		list(out, found)
	}
	if err != nil {
		return err
	}
	if err := filestore.NewSettings(settingsPath, feeds.DefaultFeed).SavePlace(p); err != nil {
		return err
	}
	fmt.Fprintf(out, "Wrote %s:\n%s\n", settingsPath, place.Describe(p))
	return nil
}

// list numbers the matches for -pick.
func list(out io.Writer, found []place.Candidate) {
	for i, c := range found {
		fmt.Fprintf(out, "%d. %s, %s (%s) at %.4f, %.4f\n", i+1, c.Name, c.Area, c.Country, c.Latitude, c.Longitude)
	}
}
