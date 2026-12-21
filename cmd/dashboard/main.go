// Command dashboard is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"fmt"
	"image"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/article"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/infrastructure/runtime"
	"remarkablepro-common/ui/screens"
	display "remarkablepro-display"
	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/infrastructure/filestore"
	"remarkablepro-display/internal/infrastructure/metoffice"
	"remarkablepro-display/internal/infrastructure/openmeteo"
	"remarkablepro-display/internal/infrastructure/sysfs"
	"remarkablepro-display/internal/ui/app"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/paint"
)

// version is set at build time from the VERSION file (-ldflags -X); -X can
// only reach a var.
var version = "0.0.0-dev"

const (
	appName      = "remarkablepro-display"
	settingsFile = "settings.json"
	cacheFile    = "snapshot.json"
	logFile      = "dashboard.log"
	keyVariable  = "QTFB_KEY"
	keyBits      = 32
)

func main() {
	os.Exit(run())
}

func run() int {
	configDir, cacheDir, err := dirs()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	log, err := runtime.OpenLog(filepath.Join(cacheDir, logFile))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer log.Close()
	if err := log.KeepStderr(); err != nil {
		log.Printf("keeping stderr: %v", err)
	}
	log.Printf("%s %s starting", appName, version)

	// Without the key there is no window to say anything in, so the log is
	// the only place this can be read.
	key, err := strconv.ParseInt(os.Getenv(keyVariable), 10, keyBits)
	if err != nil {
		log.Printf("%s is missing or not a number (%v); start the app from AppLoad", keyVariable, err)
		return 1
	}
	settings := filestore.NewSettings(filepath.Join(configDir, settingsFile), feeds.DefaultFeed)
	// The surface keeps the portrait geometry's size, the panel's own shape,
	// for the whole run; qtfb turns each frame to suit the way the tablet is
	// held, so the layout follows the tablet (FR-043).
	screen, err := qtfb.Open(int32(key), image.Pt(layout.Portrait.Width, layout.Portrait.Height), log)
	if err != nil {
		log.Printf("opening the screen: %v", err)
		return 1
	}
	defer screen.Close()
	landscape, err := paint.New(layout.Landscape)
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	portrait, err := paint.New(layout.Portrait)
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	httpClient := &http.Client{Timeout: application.SourceTimeout}
	weather := openmeteo.New(httpClient, openmeteo.ForecastURL, openmeteo.AirURL)
	snapshots := filestore.NewSnapshots(filepath.Join(cacheDir, cacheFile))
	clock := runtime.SystemClock{}
	refresher := application.NewRefresher(application.Sources{
		Weather:  weather,
		Air:      weather,
		Warnings: metoffice.New(httpClient, metoffice.Regional),
		News:     feeds.NewNews(httpClient),
	}, snapshots, clock, log)

	info, err := screens.NewInfo(display.Manifest, display.Logo, display.Licence, display.LicenceAddress)
	if err != nil {
		log.Printf("about: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Settings:  settings,
		Snapshots: snapshots,
		Battery:   sysfs.NewBattery(sysfs.PowerSupplyRoot),
		Refresher: refresher,
		Articles:  article.New(httpClient),
		Pictures:  picture.New(httpClient),
		Catalogue: feeds.Catalogue,
		Clock:     clock,
		Log:       log,
		Painters:  app.Painters{Landscape: landscape, Portrait: portrait},
		Screen:    screen,
		After:     time.After,
		Info:      info,
	}).Run(ctx)
	log.Printf("%s stopping", appName)
	return 0
}

// dirs finds the settings and cache folders under the user's own config and
// cache homes, so no path is fixed in the code.
func dirs() (config, cache string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("config folder: %w", err)
	}
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return "", "", fmt.Errorf("cache folder: %w", err)
	}
	return filepath.Join(base, appName), filepath.Join(cacheBase, appName), nil
}
