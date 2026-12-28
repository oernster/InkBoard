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
	"os"

	"inkboard/internal/infrastructure/filestore"
	"inkboard/internal/infrastructure/web"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/placesearch"
)

func main() {
	settingsPath := flag.String("settings", "", "the settings file to write the place into")
	var q lookup.Query
	flag.StringVar(&q.Country, "country", "", "the postcode's country, such as gb, us or de; with a name, the country to look in; with coordinates, gb or us for warnings")
	flag.StringVar(&q.Postcode, "postcode", "", "a postcode, with -country")
	flag.StringVar(&q.Name, "name", "", "a place's name, such as a town")
	flag.Float64Var(&q.Latitude, "lat", 0, "a latitude, with -lon and -label")
	flag.Float64Var(&q.Longitude, "lon", 0, "a longitude, with -lat and -label")
	flag.IntVar(&q.Pick, "pick", 0, "which match to take when several are listed, counted from one")
	flag.StringVar(&q.Label, "label", "", "the name shown on the dashboard, in place of the one found")
	flag.StringVar(&q.Region, "region", "", "the Met Office warnings region, in place of the one found")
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

func run(ctx context.Context, out io.Writer, settingsPath string, q lookup.Query) error {
	p, found, err := lookup.Find(ctx, placesearch.Services(web.Client()), q)
	if errors.Is(err, lookup.ErrSeveral) || errors.Is(err, lookup.ErrPick) {
		list(out, found)
	}
	if err != nil {
		return err
	}
	if err := filestore.NewSettings(settingsPath, feeds.DefaultFeed).SavePlace(p); err != nil {
		return err
	}
	fmt.Fprintf(out, "Wrote %s:\n%s\n", settingsPath, lookup.Describe(p))
	return nil
}

// list numbers the matches for -pick.
func list(out io.Writer, found []lookup.Candidate) {
	for i, c := range found {
		fmt.Fprintf(out, "%d. %s, %s (%s) at %.4f, %.4f\n", i+1, c.Name, c.Area, c.Country, c.Latitude, c.Longitude)
	}
}
