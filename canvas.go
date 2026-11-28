package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// HUDColor is a straight-alpha color. Keeping straight alpha makes isolated
// layers and final composites use the same drawing code.
type HUDColor struct {
	R, G, B, A float64
}

func RGB(hex uint32) HUDColor {
	return HUDColor{
		R: float64((hex>>16)&0xff) / 255,
		G: float64((hex>>8)&0xff) / 255,
		B: float64(hex&0xff) / 255,
		A: 1,
	}
}

func (c HUDColor) WithAlpha(a float64) HUDColor {
	c.A = clamp01(a)
	return c
}

func (c HUDColor) ScaleAlpha(f float64) HUDColor {
	c.A = clamp01(c.A * f)
	return c
}

type Canvas struct {
	W, H int
	Pix  []HUDColor
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{W: w, H: h, Pix: make([]HUDColor, w*h)}
}

func (c *Canvas) At(x, y int) HUDColor {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return HUDColor{}
	}
	return c.Pix[y*c.W+x]
}

func (c *Canvas) Set(x, y int, v HUDColor) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix[y*c.W+x] = v
}

// Over blends src over dst. Both colors use straight alpha.
func Over(dst, src HUDColor) HUDColor {
	a := src.A + dst.A*(1-src.A)
	if a <= 1e-9 {
		return HUDColor{}
	}
	return HUDColor{
		R: (src.R*src.A + dst.R*dst.A*(1-src.A)) / a,
		G: (src.G*src.A + dst.G*dst.A*(1-src.A)) / a,
		B: (src.B*src.A + dst.B*dst.A*(1-src.A)) / a,
		A: a,
	}
}

func (c *Canvas) Blend(x, y int, col HUDColor, coverage float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	coverage = clamp01(coverage)
	if coverage <= 0 || col.A <= 0 {
		return
	}
	src := col
	src.A *= coverage
	i := y*c.W + x
	c.Pix[i] = Over(c.Pix[i], src)
}

func (c *Canvas) FillRect(x, y, w, h float64, col HUDColor) {
	c.FillRoundedRect(x, y, w, h, 0, col)
}

// FillRoundedRect uses a signed distance field, which gives clean coverage
// for fractional coordinates without a platform-specific rasterizer.
func (c *Canvas) FillRoundedRect(x, y, w, h, radius float64, col HUDColor) {
	if w <= 0 || h <= 0 {
		return
	}
	radius = math.Min(radius, math.Min(w, h)/2)
	minX := maxInt(0, int(math.Floor(x))-1)
	maxX := minInt(c.W, int(math.Ceil(x+w))+1)
	minY := maxInt(0, int(math.Floor(y))-1)
	maxY := minInt(c.H, int(math.Ceil(y+h))+1)
	for py := minY; py < maxY; py++ {
		for px := minX; px < maxX; px++ {
			d := roundedRectDistance(float64(px)+0.5, float64(py)+0.5, x, y, w, h, radius)
			c.Blend(px, py, col, clamp01(0.5-d))
		}
	}
}

func (c *Canvas) StrokeRoundedRect(x, y, w, h, radius, width float64, col HUDColor) {
	if width <= 0 || w <= 0 || h <= 0 {
		return
	}
	radius = math.Min(radius, math.Min(w, h)/2)
	half := width / 2
	minX := maxInt(0, int(math.Floor(x-width/2))-1)
	maxX := minInt(c.W, int(math.Ceil(x+w+width/2))+1)
	minY := maxInt(0, int(math.Floor(y-width/2))-1)
	maxY := minInt(c.H, int(math.Ceil(y+h+width/2))+1)
	for py := minY; py < maxY; py++ {
		for px := minX; px < maxX; px++ {
			d := math.Abs(roundedRectDistance(float64(px)+0.5, float64(py)+0.5, x, y, w, h, radius))
			c.Blend(px, py, col, clamp01(half-d+0.5))
		}
	}
}

func roundedRectDistance(px, py, x, y, w, h, radius float64) float64 {
	cx := x + w/2
	cy := y + h/2
	qx := math.Abs(px-cx) - (w/2 - radius)
	qy := math.Abs(py-cy) - (h/2 - radius)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - radius
}

func (c *Canvas) FillCircle(cx, cy, radius float64, col HUDColor) {
	if radius <= 0 {
		return
	}
	minX := maxInt(0, int(math.Floor(cx-radius))-1)
	maxX := minInt(c.W, int(math.Ceil(cx+radius))+1)
	minY := maxInt(0, int(math.Floor(cy-radius))-1)
	maxY := minInt(c.H, int(math.Ceil(cy+radius))+1)
	for py := minY; py < maxY; py++ {
		for px := minX; px < maxX; px++ {
			d := math.Hypot(float64(px)+0.5-cx, float64(py)+0.5-cy)
			c.Blend(px, py, col, clamp01(radius-d+0.5))
		}
	}
}

func (c *Canvas) StrokeCircle(cx, cy, radius, width float64, col HUDColor) {
	if radius <= 0 || width <= 0 {
		return
	}
	half := width / 2
	minX := maxInt(0, int(math.Floor(cx-radius-half))-1)
	maxX := minInt(c.W, int(math.Ceil(cx+radius+half))+1)
	minY := maxInt(0, int(math.Floor(cy-radius-half))-1)
	maxY := minInt(c.H, int(math.Ceil(cy+radius+half))+1)
	for py := minY; py < maxY; py++ {
		for px := minX; px < maxX; px++ {
			d := math.Abs(math.Hypot(float64(px)+0.5-cx, float64(py)+0.5-cy) - radius)
			c.Blend(px, py, col, clamp01(half-d+0.5))
		}
	}
}

func (c *Canvas) Line(x0, y0, x1, y1, width float64, col HUDColor) {
	if width <= 0 {
		return
	}
	half := width / 2
	minX := maxInt(0, int(math.Floor(math.Min(x0, x1)-half))-1)
	maxX := minInt(c.W, int(math.Ceil(math.Max(x0, x1)+half))+1)
	minY := maxInt(0, int(math.Floor(math.Min(y0, y1)-half))-1)
	maxY := minInt(c.H, int(math.Ceil(math.Max(y0, y1)+half))+1)
	for py := minY; py < maxY; py++ {
		for px := minX; px < maxX; px++ {
			d := pointSegmentDistance(float64(px)+0.5, float64(py)+0.5, x0, y0, x1, y1)
			c.Blend(px, py, col, clamp01(half-d+0.5))
		}
	}
}

func (c *Canvas) StrokePolyline(points []Point, width float64, col HUDColor) {
	for i := 1; i < len(points); i++ {
		c.Line(points[i-1].X, points[i-1].Y, points[i].X, points[i].Y, width, col)
	}
}

// FillPolygon uses 4x4 coverage samples; HUD glyph and icon polygons are small,
// so this stays fast while preserving diagonal edges.
func (c *Canvas) FillPolygon(points []Point, col HUDColor) {
	if len(points) < 3 {
		return
	}
	minX, minY := points[0].X, points[0].Y
	maxX, maxY := points[0].X, points[0].Y
	for _, p := range points[1:] {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	for py := maxInt(0, int(math.Floor(minY))); py < minInt(c.H, int(math.Ceil(maxY))); py++ {
		for px := maxInt(0, int(math.Floor(minX))); px < minInt(c.W, int(math.Ceil(maxX))); px++ {
			hits := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					x := float64(px) + (float64(sx)+0.5)/4
					y := float64(py) + (float64(sy)+0.5)/4
					if pointInPolygon(x, y, points) {
						hits++
					}
				}
			}
			c.Blend(px, py, col, float64(hits)/16)
		}
	}
}

func (c *Canvas) Composite(src *Canvas, ox, oy int) {
	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			s := src.Pix[y*src.W+x]
			if s.A <= 0 {
				continue
			}
			c.Blend(ox+x, oy+y, s, 1)
		}
	}
}

func (c *Canvas) ToRGBA() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	for i, p := range c.Pix {
		a := clamp01(p.A)
		img.Pix[i*4+0] = byte(math.Round(clamp01(p.R) * 255))
		img.Pix[i*4+1] = byte(math.Round(clamp01(p.G) * 255))
		img.Pix[i*4+2] = byte(math.Round(clamp01(p.B) * 255))
		img.Pix[i*4+3] = byte(math.Round(a * 255))
	}
	return img
}

func SavePNG(path string, c *Canvas) error {
	img := c.ToRGBA()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}

func pointSegmentDistance(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	den := dx*dx + dy*dy
	if den == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := clamp01(((px-x0)*dx + (py-y0)*dy) / den)
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}

func pointInPolygon(x, y float64, pts []Point) bool {
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		yi, yj := pts[i].Y, pts[j].Y
		if (yi > y) != (yj > y) {
			xi, xj := pts[i].X, pts[j].X
			if x < (xj-xi)*(y-yi)/(yj-yi)+xi {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func rgbOf(c color.Color) HUDColor {
	r, g, b, a := c.RGBA()
	if a == 0 {
		return HUDColor{}
	}
	return HUDColor{
		R: float64(r) / float64(a),
		G: float64(g) / float64(a),
		B: float64(b) / float64(a),
		A: float64(a) / 65535,
	}
}
