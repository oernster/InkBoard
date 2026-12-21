package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-display/internal/domain"
	"remarkablepro-display/internal/ui/theme"

	"remarkablepro-common/ui/canvas"
)

// Weather icons are drawn on a grid where one unit is one pixel at scale 1,
// centred on the icon's middle; the grid matches LAYOUT-MOCKUP.svg.
const (
	sunRadius    = 70.0
	rayInner     = 20.0
	rayLength    = 25.0
	rayWidth     = 10.0
	rayCount     = 8
	cloudEdge    = 5.0
	dropWidth    = 8.0
	dropLength   = 30.0
	dropSlant    = 10.0
	dropGap      = 30.0
	dropTop      = 72.0
	flakeRadius  = 10.0
	flakeEdge    = 3.0
	fogWidth     = 14.0
	fogHalf      = 90.0
	fogSpacing   = 30.0
	fogLines     = 4
	nightCut     = 0.85
	unknownScale = 120.0
)

// cloudParts is the cloud's outline: three humps over a flat base.
var (
	cloudHumps = [][3]float64{{-55, 10, 45}, {15, -15, 65}, {70, 15, 42}}
	cloudBase  = [4]float64{-55, 15, 70, 57}
	boltShape  = [][2]float64{{10, 60}, {-20, 110}, {0, 110}, {-15, 150}, {30, 95}, {8, 95}, {22, 60}}
	sunOffset  = map[domain.Condition][3]float64{
		domain.ConditionClear: {0, 0, 1}, domain.ConditionMainlyClear: {-20, -20, 0.95},
		domain.ConditionPartlyCloudy: {-10, -40, 1}, domain.ConditionShowers: {-50, -55, 0.7},
	}
	cloudOffset = map[domain.Condition][3]float64{
		domain.ConditionMainlyClear: {40, 50, 0.55}, domain.ConditionPartlyCloudy: {-10, 30, 0.9},
		domain.ConditionShowers: {10, -10, 0.9}, domain.ConditionDrizzle: {0, -30, 1},
		domain.ConditionRain: {0, -30, 1}, domain.ConditionSnow: {0, -30, 1}, domain.ConditionThunder: {0, -40, 1},
	}
	dropCount = map[domain.Condition]int{
		domain.ConditionDrizzle: 2, domain.ConditionRain: 3, domain.ConditionShowers: 3,
	}
)

// weather draws the icon for a condition centred on (cx, cy).
func (c frame) weather(cond domain.Condition, isDay bool, cx, cy, s float64) {
	switch cond {
	case domain.ConditionUnknown:
		c.Text("?", int(cx), int(cy+unknownScale*s/2), int(unknownScale*s), true, theme.Black, canvas.Middle)
		return
	case domain.ConditionOvercast:
		c.cloud(cx-30*s, cy-25*s, 0.75*s)
		c.cloud(cx+20*s, cy+20*s, 0.9*s)
		return
	case domain.ConditionFog:
		for i := 0; i < fogLines; i++ {
			y := cy + (float64(i)-float64(fogLines-1)/2)*fogSpacing*s
			shift := float64(i%2) * fogSpacing * s
			c.Line(cx-fogHalf*s+shift, y, cx+fogHalf*s-fogSpacing*s+shift, y, fogWidth*s, theme.Cloud)
		}
		return
	}
	if o, ok := sunOffset[cond]; ok {
		c.sun(cx+o[0]*s, cy+o[1]*s, sunRadius*o[2]*s, isDay)
	}
	o, ok := cloudOffset[cond]
	if !ok {
		return
	}
	ccx, ccy, cs := cx+o[0]*s, cy+o[1]*s, o[2]*s
	c.cloud(ccx, ccy, cs)
	below := ccy + dropTop*cs
	switch cond {
	case domain.ConditionSnow:
		for i := -1; i <= 1; i++ {
			x := ccx + float64(i)*dropGap*cs
			c.Disc(x, below+flakeRadius*cs, (flakeRadius+flakeEdge)*cs, theme.Black)
			c.Disc(x, below+flakeRadius*cs, flakeRadius*cs, theme.Snow)
		}
	case domain.ConditionThunder:
		pts := make([][2]float64, len(boltShape))
		for i, p := range boltShape {
			pts[i] = [2]float64{ccx + p[0]*cs, ccy + p[1]*cs}
		}
		c.Polygon(pts, theme.Lightning)
		c.outline(pts, flakeEdge*cs, theme.Black)
	default:
		n := dropCount[cond]
		for i := 0; i < n; i++ {
			x := ccx + (float64(i)-float64(n-1)/2)*dropGap*cs
			c.Line(x, below, x-dropSlant*cs, below+dropLength*cs, dropWidth*cs, theme.Water)
		}
	}
}

// sun draws the sun with its rays by day and a crescent moon by night.
func (c frame) sun(cx, cy, r float64, isDay bool) {
	if !isDay {
		c.Disc(cx, cy, r, theme.Sun)
		c.Disc(cx+r*(1-nightCut), cy-r*(1-nightCut), r*nightCut, theme.White)
		return
	}
	c.Disc(cx, cy, r, theme.Sun)
	scale := r / sunRadius
	for i := 0; i < rayCount; i++ {
		a := float64(i) * 2 * math.Pi / rayCount
		in, out := r+rayInner*scale, r+(rayInner+rayLength)*scale
		c.Line(cx+in*math.Cos(a), cy+in*math.Sin(a), cx+out*math.Cos(a), cy+out*math.Sin(a), rayWidth*scale, theme.Sun)
	}
}

// cloud draws an outlined grey cloud: a black silhouette, then a smaller
// grey one on top.
func (c frame) cloud(cx, cy, s float64) {
	for pass, col := range []color.Color{theme.Black, theme.Cloud} {
		grow := cloudEdge * s * float64(1-pass)
		for _, h := range cloudHumps {
			c.Disc(cx+h[0]*s, cy+h[1]*s, h[2]*s+grow, col)
		}
		b := cloudBase
		c.Polygon([][2]float64{
			{cx + b[0]*s, cy + b[1]*s}, {cx + b[2]*s, cy + b[1]*s},
			{cx + b[2]*s, cy + b[3]*s + grow}, {cx + b[0]*s, cy + b[3]*s + grow},
		}, col)
	}
}

// outline strokes a closed polygon.
func (c frame) outline(pts [][2]float64, width float64, col color.Color) {
	for i := range pts {
		next := pts[(i+1)%len(pts)]
		c.Line(pts[i][0], pts[i][1], next[0], next[1], width, col)
	}
}

// moon draws the phase pixel by pixel: lit part white, dark part black.
func (c frame) moon(cx, cy, r, fraction, edge float64) {
	lit, waxing := domain.MoonLit(fraction)
	k := 1 - 2*lit
	box := image.Rect(int(cx-r), int(cy-r), int(cx+r)+1, int(cy+r)+1)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		dy := (float64(y) + 0.5 - cy) / r
		for x := box.Min.X; x < box.Max.X; x++ {
			dx := (float64(x) + 0.5 - cx) / r
			if dx*dx+dy*dy > 1 {
				continue
			}
			w := math.Sqrt(1 - dy*dy)
			on := dx >= w*k
			if !waxing {
				on = dx <= -w*k
			}
			col := theme.Black
			if on {
				col = theme.White
			}
			c.Img.SetRGBA(x, y, col)
		}
	}
	c.Ring(cx, cy, r, edge, theme.Black)
}

// rotate turns a shape about the origin by a compass bearing (0 is up,
// clockwise) and moves it to (cx, cy). Shapes are drawn pointing east.
func rotate(shape [][2]float64, bearing, cx, cy float64) [][2]float64 {
	const east = 90.0
	a := (bearing - east) * math.Pi / 180
	out := make([][2]float64, len(shape))
	for i, p := range shape {
		out[i] = [2]float64{cx + p[0]*math.Cos(a) - p[1]*math.Sin(a), cy + p[0]*math.Sin(a) + p[1]*math.Cos(a)}
	}
	return out
}

var (
	arrowShape   = [][2]float64{{-36, -24}, {36, 0}, {-36, 24}, {-18, 0}}
	arrowEdge    = 3.0
	dropletShape = [][2]float64{{-20, 8}, {0, -32}, {20, 8}}
	dropletRound = [3]float64{0, 14, 22}
)

func (c frame) windArrow(bearing, cx, cy float64, col color.Color) {
	pts := rotate(arrowShape, bearing, cx, cy)
	c.Polygon(pts, col)
	c.outline(pts, arrowEdge, theme.Black)
}

func (c frame) droplet(cx, cy float64) {
	pts := make([][2]float64, len(dropletShape))
	for i, p := range dropletShape {
		pts[i] = [2]float64{cx + p[0], cy + p[1]}
	}
	c.Polygon(pts, theme.Water)
	c.Disc(cx+dropletRound[0], cy+dropletRound[1], dropletRound[2], theme.Water)
}

// bezier samples a quadratic curve.
func bezier(from, ctrl, to [2]float64, steps int) [][2]float64 {
	pts := make([][2]float64, steps+1)
	for i := range pts {
		t := float64(i) / float64(steps)
		u := 1 - t
		pts[i] = [2]float64{
			u*u*from[0] + 2*u*t*ctrl[0] + t*t*to[0],
			u*u*from[1] + 2*u*t*ctrl[1] + t*t*to[1],
		}
	}
	return pts
}

// Air-quality face, on the mock-up's grid around the face's centre.
const (
	faceRadius = 105.0
	faceEdge   = 5.0
	eyeRadius  = 13.0
	eyeX       = 35.0
	eyeY       = -30.0
	mouthHalf  = 50.0
	mouthY     = 30.0
	mouthBend  = 45.0
	mouthWidth = 10.0
	curveSteps = 12
)

func (c frame) airFace(b domain.AirBand, cx, cy float64) {
	c.Disc(cx, cy, faceRadius, theme.AirBand(b))
	c.Ring(cx, cy, faceRadius, faceEdge, theme.Black)
	c.Disc(cx-eyeX, cy+eyeY, eyeRadius, theme.Black)
	c.Disc(cx+eyeX, cy+eyeY, eyeRadius, theme.Black)
	bend := mouthBend
	switch {
	case b == domain.AirModerate:
		bend = 0
	case b > domain.AirModerate:
		bend = -mouthBend
	}
	mouth := bezier([2]float64{cx - mouthHalf, cy + mouthY}, [2]float64{cx, cy + mouthY + bend}, [2]float64{cx + mouthHalf, cy + mouthY}, curveSteps)
	c.Polyline(mouth, mouthWidth, func(int) color.Color { return theme.Black })
}
