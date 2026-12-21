package paint

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/theme"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
)

// TestTheTemperatureClearsTheWeatherIcon holds the temperature and its unit
// clear of the widest weather icon in both layouts, a cold "-20" included,
// without shrinking a temperature that already fits.
func TestTheTemperatureClearsTheWeatherIcon(t *testing.T) {
	fits := []string{"7", "35"}
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Current
		unit := c.TextWidth(unitCelsius, layout.UnitPx, false)
		for _, temp := range append([]string{"-5", "-20", "-50"}, fits...) {
			size := c.temperatureSize(r, temp)
			end := r.Min.X + tempX + c.TextWidth(temp, size, true) + unitGap + unit
			if end+iconClearance > iconLeft(r) {
				t.Errorf("%v: %q at %d px ends at %d, into the icon at %d", r, temp, size, end, iconLeft(r))
			}
		}
		if g.Current == layout.Landscape.Current {
			for _, temp := range fits {
				if size := c.temperatureSize(r, temp); size != layout.TemperaturePx {
					t.Errorf("%q shrank to %d px though it fits at %d", temp, size, layout.TemperaturePx)
				}
			}
		}
	}
}

// TestTheUVBandBadgeStaysInItsPanel holds every band's badge inside the
// current conditions panel in both layouts, clear of the right-hand inset
// the place name keeps.
func TestTheUVBandBadgeStaysInItsPanel(t *testing.T) {
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Current
		inside := image.Rect(r.Min.X+layout.Border, r.Min.Y+layout.Border, r.Max.X-placeInset, r.Max.Y-layout.Border)
		for b := domain.UVLow; b <= domain.UVExtreme; b++ {
			if box := c.uvBandBox(r, b.String()); !box.In(inside) {
				t.Errorf("%v: %q badge %v is not inside %v", r, b, box, inside)
			}
		}
	}
}

// columnLines is how many separate lines of ink the readings column of the
// current conditions panel shows: any two of its rows touching merge. It
// stops short of the panel's rounded corners, which would count as a line.
func columnLines(img image.Image, r image.Rectangle) int {
	x0, x1 := r.Max.X-readingsFromRight-readingIcon, r.Max.X-int(layout.Radius)
	white := color.RGBAModel.Convert(theme.White)
	lines, inLine := 0, false
	for y := r.Min.Y + layout.Border; y < r.Max.Y-layout.Border; y++ {
		ink := false
		for x := x0; x < x1 && !ink; x++ {
			ink = img.At(x, y) != white
		}
		if ink && !inLine {
			lines++
		}
		inLine = ink
	}
	return lines
}

// TestTheReadingsColumnKeepsItsLinesApart draws the current conditions with
// every reading present, an extreme UV and the wind from each quarter; it
// finds the place, wind, humidity, pressure, UV and UV band lines apart.
func TestTheReadingsColumnKeepsItsLinesApart(t *testing.T) {
	const want = 6
	for _, g := range []struct {
		geo layout.Geometry
		l   surface.Layout
	}{{layout.Landscape, surface.Landscape}, {layout.Portrait, surface.Portrait}} {
		p := painterIn(t, g.geo)
		for _, from := range []float64{0, 90, 180, 270} {
			snap := sampleSnapshot(6, false)
			w := snap.Weather.Value
			w.Current.WindFromDegrees = from
			for i := range w.Days {
				w.Days[i].UVMax = 11
			}
			snap.Weather = domain.Fresh(w, sampleAt)
			v := application.ComposeView(sampleSettings(), g.l, snap, domain.Battery{Percent: 100}, nil, sampleAt)
			if got := columnLines(p.Dashboard(v), g.geo.Current); got != want {
				t.Errorf("%v, wind from %v: %d lines in the readings column, want %d", g.geo.Current, from, got, want)
			}
		}
	}
}

// TestWeatherIconsStayWithinTheirReach draws every condition's icon by day
// and by night; it finds nothing of it farther left of its centre than
// iconReach, which the temperature keeps clear of.
func TestWeatherIconsStayWithinTheirReach(t *testing.T) {
	p := painter(t)
	const size = 4 * iconReach
	mid := size / 2
	white := color.RGBAModel.Convert(theme.White)
	// ConditionThunder is the last condition the domain declares.
	for cond := domain.ConditionUnknown; cond <= domain.ConditionThunder; cond++ {
		for _, day := range []bool{true, false} {
			c := frame{Canvas: canvas.NewWhite(p.fonts, size, size), p: p}
			c.weather(cond, day, float64(mid), float64(mid), 1)
			for y := 0; y < size; y++ {
				for x := 0; x < mid-iconReach; x++ {
					if c.Img.At(x, y) != white {
						t.Fatalf("%s (day %v) reaches %d px left of its centre, past %d", cond, day, mid-x, iconReach)
					}
				}
			}
		}
	}
}
