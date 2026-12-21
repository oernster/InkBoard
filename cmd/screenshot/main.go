// Command screenshot draws the dashboard on a computer from real data, for
// the pictures in the README and on the project site: it wires the app's
// own adapters for the place in a settings file and hands them to ui/shot.
//
//	go run ./cmd/screenshot -settings <settings.json> -out docs
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"inkboard"
	"inkboard/internal/application"
	"inkboard/internal/infrastructure/filestore"
	"inkboard/internal/infrastructure/metoffice"
	"inkboard/internal/infrastructure/nws"
	"inkboard/internal/infrastructure/openmeteo"
	"inkboard/internal/ui/shot"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/runtime"
	"remarkablepro-common/ui/screens"
)

func main() {
	settingsPath := flag.String("settings", "", "the settings file naming the place")
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	if err := run(*settingsPath, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(settingsPath, out string) error {
	if settingsPath == "" {
		return errors.New("-settings is required")
	}
	s, err := filestore.NewSettings(settingsPath, feeds.DefaultFeed).Load()
	if err != nil {
		return fmt.Errorf("settings: %w", err)
	}
	scratch, err := os.MkdirTemp("", "dashboard-screenshot")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)

	info, err := screens.NewInfo(screens.Files{Manifest: inkboard.Manifest, Logo: inkboard.Logo, Subtitle: inkboard.Subtitle, Version: inkboard.Version, Licence: inkboard.Licence, Address: inkboard.LicenceAddress})
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	httpClient := &http.Client{Timeout: application.SourceTimeout}
	weather := openmeteo.New(httpClient, openmeteo.ForecastURL, openmeteo.AirURL)
	clock := runtime.SystemClock{}
	refresher := application.NewRefresher(application.Sources{
		Weather: weather,
		Air:     weather,
		Warnings: application.WarningsBy{
			MetOffice: metoffice.New(httpClient, metoffice.Regional),
			// The National Weather Service asks every caller to name itself.
			NWS: nws.New(httpClient, nws.AlertsURL, info.About.Title),
		},
		News: feeds.NewNews(httpClient),
	}, filestore.NewSnapshots(filepath.Join(scratch, "snapshot.json")), clock, log.Default())
	shots, err := shot.Draw(context.Background(), s, refresher, clock.Now(), info.About)
	if err != nil {
		return err
	}
	for _, sh := range shots {
		if err := save(filepath.Join(out, sh.Name), sh); err != nil {
			return err
		}
	}
	return nil
}

func save(path string, sh shot.Shot) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sh.Image); err != nil {
		f.Close()
		return err
	}
	fmt.Println("wrote", path)
	return f.Close()
}
