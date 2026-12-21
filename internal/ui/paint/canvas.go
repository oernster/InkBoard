// Package paint draws a DashboardView into an image in one layout's geometry. It places what
// the application formatted; it never formats a reading itself.
package paint

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"remarkablepro-display/internal/ui/layout"
)

// DejaVu Sans 2.37; licence in fonts/LICENSE-DejaVu.txt.
var (
	//go:embed fonts/DejaVuSans.ttf
	regularTTF []byte
	//go:embed fonts/DejaVuSans-Bold.ttf
	boldTTF []byte
)

const (
	// kappa places cubic control points so four curves approximate a circle.
	kappa = 0.5522847498
	// cornerSteps is how many straight pieces approximate a rounded corner.
	cornerSteps = 8
	// fontDPI makes a face's Size equal to its height in pixels.
	fontDPI = 72
)

type faceKey struct {
	size int
	bold bool
}

// Painter draws frames in one layout's geometry. It parses the embedded fonts
// once and keeps the faces it has made.
type Painter struct {
	g             layout.Geometry
	regular, bold *opentype.Font
	faces         map[faceKey]font.Face
}

// New parses the embedded fonts for a painter drawing in g. A failure is a
// build defect, since the font files are part of the binary.
func New(g layout.Geometry) (*Painter, error) {
	regular, err := opentype.Parse(regularTTF)
	if err != nil {
		return nil, fmt.Errorf("embedded regular font: %w", err)
	}
	bold, err := opentype.Parse(boldTTF)
	if err != nil {
		return nil, fmt.Errorf("embedded bold font: %w", err)
	}
	return &Painter{g: g, regular: regular, bold: bold, faces: map[faceKey]font.Face{}}, nil
}

// Geometry is the layout this painter draws in, which taps on its frames are
// read against.
func (p *Painter) Geometry() layout.Geometry { return p.g }

func (p *Painter) face(size int, isBold bool) font.Face {
	key := faceKey{size, isBold}
	if f, ok := p.faces[key]; ok {
		return f
	}
	src := p.regular
	if isBold {
		src = p.bold
	}
	// NewFace fails only for a non-positive size or DPI; both are constants
	// of this package, so a failure here is a programming defect.
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: fontDPI, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	p.faces[key] = f
	return f
}

// Anchor positions text horizontally against its x coordinate.
type Anchor int

const (
	Start Anchor = iota
	Middle
	End
)

// canvas is one frame being drawn.
type canvas struct {
	img *image.RGBA
	p   *Painter
}

func (c canvas) fill(r image.Rectangle, col color.Color) {
	draw.Draw(c.img, r, image.NewUniform(col), image.Point{}, draw.Src)
}

// pen draws into a rasterizer that covers only a shape's bounding box; it
// moves frame coordinates into the box.
type pen struct {
	z      *vector.Rasterizer
	ox, oy float64
}

func (p pen) moveTo(x, y float64) { p.z.MoveTo(float32(x-p.ox), float32(y-p.oy)) }
func (p pen) lineTo(x, y float64) { p.z.LineTo(float32(x-p.ox), float32(y-p.oy)) }
func (p pen) cubeTo(ax, ay, bx, by, x, y float64) {
	p.z.CubeTo(float32(ax-p.ox), float32(ay-p.oy), float32(bx-p.ox), float32(by-p.oy), float32(x-p.ox), float32(y-p.oy))
}

// shape rasterises the path built by build inside box and paints it in col.
// A rasterizer the size of the whole frame per shape cost 27 s for a test
// run of four frames; one the size of the shape is what the work needs.
func (c canvas) shape(col color.Color, box image.Rectangle, build func(p pen)) {
	box = box.Inset(-1).Intersect(c.img.Bounds())
	if box.Empty() {
		return
	}
	z := vector.NewRasterizer(box.Dx(), box.Dy())
	build(pen{z: z, ox: float64(box.Min.X), oy: float64(box.Min.Y)})
	z.Draw(c.img, box, image.NewUniform(col), image.Point{})
}

// bounds is the whole-pixel box around points.
func bounds(pts [][2]float64) image.Rectangle {
	minX, minY, maxX, maxY := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, p := range pts {
		minX, minY = math.Min(minX, p[0]), math.Min(minY, p[1])
		maxX, maxY = math.Max(maxX, p[0]), math.Max(maxY, p[1])
	}
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
}

func circleBox(cx, cy, r float64) image.Rectangle {
	return bounds([][2]float64{{cx - r, cy - r}, {cx + r, cy + r}})
}

// circlePath adds a circle; the direction decides whether it adds or cuts.
func circlePath(p pen, cx, cy, r float64, clockwise bool) {
	k, s := kappa*r, 1.0
	if !clockwise {
		s = -1
	}
	p.moveTo(cx+r, cy)
	p.cubeTo(cx+r, cy+s*k, cx+k, cy+s*r, cx, cy+s*r)
	p.cubeTo(cx-k, cy+s*r, cx-r, cy+s*k, cx-r, cy)
	p.cubeTo(cx-r, cy-s*k, cx-k, cy-s*r, cx, cy-s*r)
	p.cubeTo(cx+k, cy-s*r, cx+r, cy-s*k, cx+r, cy)
	p.z.ClosePath()
}

func polygonPath(p pen, pts [][2]float64) {
	p.moveTo(pts[0][0], pts[0][1])
	for _, pt := range pts[1:] {
		p.lineTo(pt[0], pt[1])
	}
	p.z.ClosePath()
}

func (c canvas) disc(cx, cy, r float64, col color.Color) {
	c.shape(col, circleBox(cx, cy, r), func(p pen) { circlePath(p, cx, cy, r, true) })
}

func (c canvas) ring(cx, cy, r, width float64, col color.Color) {
	c.shape(col, circleBox(cx, cy, r), func(p pen) {
		circlePath(p, cx, cy, r, true)
		circlePath(p, cx, cy, r-width, false)
	})
}

func (c canvas) polygon(pts [][2]float64, col color.Color) {
	c.shape(col, bounds(pts), func(p pen) { polygonPath(p, pts) })
}

// line draws a segment of the given width with round ends.
func (c canvas) line(x1, y1, x2, y2, width float64, col color.Color) {
	dx, dy := x2-x1, y2-y1
	if length := math.Hypot(dx, dy); length > 0 {
		nx, ny := -dy/length*width/2, dx/length*width/2
		c.polygon([][2]float64{{x1 + nx, y1 + ny}, {x2 + nx, y2 + ny}, {x2 - nx, y2 - ny}, {x1 - nx, y1 - ny}}, col)
	}
	c.disc(x1, y1, width/2, col)
	c.disc(x2, y2, width/2, col)
}

// polyline joins points with round-jointed segments, each in its own colour.
func (c canvas) polyline(pts [][2]float64, width float64, colour func(i int) color.Color) {
	for i := 1; i < len(pts); i++ {
		c.line(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], width, colour(i))
	}
}

// roundRectPoints walks a rounded rectangle clockwise.
func roundRectPoints(r image.Rectangle, rad float64) [][2]float64 {
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	centres := [][2]float64{{x1 - rad, y0 + rad}, {x1 - rad, y1 - rad}, {x0 + rad, y1 - rad}, {x0 + rad, y0 + rad}}
	var pts [][2]float64
	for corner, ctr := range centres {
		start := -math.Pi/2 + float64(corner)*math.Pi/2
		for i := 0; i <= cornerSteps; i++ {
			a := start + float64(i)/cornerSteps*math.Pi/2
			pts = append(pts, [2]float64{ctr[0] + rad*math.Cos(a), ctr[1] + rad*math.Sin(a)})
		}
	}
	return pts
}

func reversed(pts [][2]float64) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, pt := range pts {
		out[len(pts)-1-i] = pt
	}
	return out
}

// panel draws a rounded outline of the given width, filled when fill is set.
func (c canvas) panel(r image.Rectangle, rad, width float64, fill, edge color.Color) {
	if fill != nil {
		c.polygon(roundRectPoints(r, rad), fill)
	}
	inner := r.Inset(int(width))
	c.shape(edge, r, func(p pen) {
		polygonPath(p, roundRectPoints(r, rad))
		polygonPath(p, reversed(roundRectPoints(inner, math.Max(rad-width, 0))))
	})
}

// textWidth measures a string at a size in pixels.
func (c canvas) textWidth(s string, size int, isBold bool) int {
	return font.MeasureString(c.p.face(size, isBold), s).Ceil()
}

// fits reports whether s fits a width at a size.
func (c canvas) fits(width, size int, isBold bool) func(string) bool {
	return func(s string) bool { return c.textWidth(s, size, isBold) <= width }
}

// text draws s with its baseline at y, anchored at x; it returns the x where
// the text ends.
func (c canvas) text(s string, x, y, size int, isBold bool, col color.Color, a Anchor) int {
	f := c.p.face(size, isBold)
	w := font.MeasureString(f, s).Ceil()
	switch a {
	case Middle:
		x -= w / 2
	case End:
		x -= w
	}
	d := font.Drawer{Dst: c.img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
	return x + w
}
