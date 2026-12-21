// Command dashboard is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/infrastructure/article"
	"remarkablepro-display/internal/infrastructure/feeds"
	"remarkablepro-display/internal/infrastructure/filestore"
	"remarkablepro-display/internal/infrastructure/openmeteo"
	"remarkablepro-display/internal/infrastructure/qtfb"
	"remarkablepro-display/internal/infrastructure/runtime"
	"remarkablepro-display/internal/infrastructure/sysfs"
	"remarkablepro-display/internal/ui/app"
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
	screen, err := qtfb.Open(int32(key), log)
	if err != nil {
		log.Printf("opening the screen: %v", err)
		return 1
	}
	defer screen.Close()
	painter, err := paint.New()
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
		Warnings: feeds.NewMetOffice(httpClient, feeds.MetOfficeRegional),
		News:     feeds.NewNews(httpClient),
	}, snapshots, clock, log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Settings:  filestore.NewSettings(filepath.Join(configDir, settingsFile), feeds.DefaultFeed),
		Snapshots: snapshots,
		Battery:   sysfs.NewBattery(sysfs.PowerSupplyRoot),
		Refresher: refresher,
		Articles:  article.New(httpClient),
		Catalogue: feeds.Catalogue,
		Clock:     clock,
		Log:       log,
		Painter:   painter,
		Screen:    screen,
		After:     time.After,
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
