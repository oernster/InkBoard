package paint

import (
	"image"
	"image/color"
	"testing"

	"inkboard/internal/domain"
	"inkboard/internal/ui/layout"
	"inkboard/internal/ui/theme"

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

// TestTheUVRowFitsItsPanel puts the UV row after the widest maximum and
// minimum (then after none) with every band: the row stays inside the
// current conditions panel, its band's badge follows the index, it sits
// below the pressure and the condition ends above both it and the maximum.
func TestTheUVRowFitsItsPanel(t *testing.T) {
	const index = "11"
	for _, g := range layouts {
		p := painterIn(t, g)
		c := frame{Canvas: canvas.New(p.fonts, 1, 1), p: p}
		r := g.Current
		inside := image.Rect(r.Min.X+layout.Border, r.Min.Y+layout.Border, r.Max.X-placeInset, r.Max.Y-layout.Border)
		ascent, descent := c.TextHeight(layout.MaxMinPx, false)
		y := r.Min.Y + maxMinY
		conditionFoot := r.Min.Y + conditionY + descent
		if top := y - ascent; conditionFoot >= top {
			t.Errorf("%v: the condition ends at %d, into the maximum from %d", r, conditionFoot, top)
		}
		for _, mm := range [][2]string{{"-20°", "-30°"}, {"", ""}} {
			for b := domain.UVLow; b <= domain.UVExtreme; b++ {
				badge, indexX, named := c.uvRow(c.uvStart(mm[0], mm[1], r), y, index, b.String())
				row := badge.Union(named)
				if !row.In(inside) {
					t.Errorf("%v, %q: row %v is not inside %v", r, b, row, inside)
				}
				if after := indexX + c.TextWidth(index, layout.MaxMinPx, false); named.Min.X <= after {
					t.Errorf("%v, %q: badge starts at %d, on the index ending %d", r, b, named.Min.X, after)
				}
				if foot := r.Min.Y + pressureY + descent; row.Min.Y <= foot {
					t.Errorf("%v, %q: row top %d reaches the pressure ending %d", r, b, row.Min.Y, foot)
				}
				if badge.Min.Y != named.Min.Y || badge.Dy() != named.Dy() {
					t.Errorf("%v, %q: the UV badge %v and the band's %v differ in height or top", r, b, badge, named)
				}
				if row.Min.Y <= conditionFoot {
					t.Errorf("%v, %q: row top %d reaches the condition ending %d", r, b, row.Min.Y, conditionFoot)
				}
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
