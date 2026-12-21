// Package shot draws the dashboard once from fresh data in both layouts: the
// pictures in the README and on the project site, written by cmd/screenshot.
// The battery reads as unknown, since a computer has no tablet battery.
package shot

import (
	"context"
	"errors"
	"image"
	"time"

	"inkboard/internal/application"
	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/paint"
	"remarkablepro-common/ui/screens"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// errNoBattery stands for the battery a computer does not have; the footer
// then shows the unknown reading.
var errNoBattery = errors.New("no tablet battery on a computer")

// Draw fetches every source once for the place in s, then paints the result
// in the landscape layout and the portrait one, in that order, under the
// banner about describes.
func Draw(ctx context.Context, s domain.Settings, r application.Refresher, now time.Time, about screens.About) ([]Shot, error) {
	snap := r.Refresh(ctx, s, domain.Snapshot{})
	var out []Shot
	for _, l := range []struct {
		name string
		g    layout.Geometry
	}{{"inkboard-landscape.png", layout.Landscape}, {"inkboard-portrait.png", layout.Portrait}} {
		p, err := paint.New(l.g, about)
		if err != nil {
			return nil, err
		}
		v := application.ComposeView(s, l.g.Layout, snap, domain.Battery{}, errNoBattery, now)
		out = append(out, Shot{Name: l.name, Image: p.Dashboard(v)})
	}
	return out, nil
}
