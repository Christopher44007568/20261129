package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type Canvas struct {
	W, H  int
	Scale int
	Img   *image.RGBA
}

func NewCanvas(w, h, scale int) *Canvas {
	if scale < 1 {
		scale = 1
	}
	return &Canvas{
		W: w, H: h, Scale: scale,
		Img: image.NewRGBA(image.Rect(0, 0, w*scale, h*scale)),
	}
}

func (c *Canvas) Fill(col color.RGBA) {
	for i := 0; i < len(c.Img.Pix); i += 4 {
		c.Img.Pix[i] = col.R
		c.Img.Pix[i+1] = col.G
		c.Img.Pix[i+2] = col.B
		c.Img.Pix[i+3] = 255
	}
}

func (c *Canvas) verticalGradient(top, bottom color.RGBA) {
	for y := 0; y < c.Img.Bounds().Dy(); y++ {
		t := float64(y) / float64(c.Img.Bounds().Dy()-1)
		col := mixRGBA(top, bottom, t)
		for x := 0; x < c.Img.Bounds().Dx(); x++ {
			c.Img.SetRGBA(x, y, col)
		}
	}
}

func mixRGBA(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(lerp(float64(a.R), float64(b.R), t)),
		G: uint8(lerp(float64(a.G), float64(b.G), t)),
		B: uint8(lerp(float64(a.B), float64(b.B), t)),
		A: 255,
	}
}

func (c *Canvas) blendPixel(x, y int, col color.RGBA, coverage float64) {
	if coverage <= 0 || x < 0 || y < 0 || x >= c.Img.Bounds().Dx() || y >= c.Img.Bounds().Dy() {
		return
	}
	a := coverage * (float64(col.A) / 255)
	if a <= 0 {
		return
	}
	off := c.Img.PixOffset(x, y)
	p := c.Img.Pix[off : off+4]
	inv := 1 - a
	p[0] = uint8(float64(col.R)*a + float64(p[0])*inv)
	p[1] = uint8(float64(col.G)*a + float64(p[1])*inv)
	p[2] = uint8(float64(col.B)*a + float64(p[2])*inv)
	p[3] = 255
}

func (c *Canvas) FillEllipse(center Vec2, radii Vec2, rotation float64, col color.RGBA) {
	if radii.X <= 0 || radii.Y <= 0 {
		return
	}
	s := float64(c.Scale)
	sinA, cosA := math.Sin(-rotation), math.Cos(-rotation)
	ex := radii.X + 2/s
	ey := radii.Y + 2/s
	minX := center.X - math.Hypot(ex*cosA, ey*sinA)
	maxX := center.X + math.Hypot(ex*cosA, ey*sinA)
	minY := center.Y - math.Hypot(ex*sinA, ey*cosA)
	maxY := center.Y + math.Hypot(ex*sinA, ey*cosA)
	for py := int(math.Floor(minY * s)); py <= int(math.Ceil(maxY*s)); py++ {
		wy := (float64(py) + 0.5) / s
		for px := int(math.Floor(minX * s)); px <= int(math.Ceil(maxX*s)); px++ {
			wx := (float64(px) + 0.5) / s
			dx, dy := wx-center.X, wy-center.Y
			lx := dx*cosA - dy*sinA
			ly := dx*sinA + dy*cosA
			q := math.Hypot(lx/radii.X, ly/radii.Y)
			cov := clamp((1-q)*math.Min(radii.X, radii.Y)*s+0.5, 0, 1)
			c.blendPixel(px, py, col, cov)
		}
	}
}

func (c *Canvas) FillCircle(center Vec2, radius float64, col color.RGBA) {
	c.FillEllipse(center, Vec2{radius, radius}, 0, col)
}

func (c *Canvas) FillCapsule(a, b Vec2, radius float64, col color.RGBA) {
	if radius <= 0 {
		return
	}
	s := float64(c.Scale)
	minX := math.Min(a.X, b.X) - radius - 2/s
	maxX := math.Max(a.X, b.X) + radius + 2/s
	minY := math.Min(a.Y, b.Y) - radius - 2/s
	maxY := math.Max(a.Y, b.Y) + radius + 2/s
	ab := b.Sub(a)
	den := ab.Dot(ab)
	for py := int(math.Floor(minY * s)); py <= int(math.Ceil(maxY*s)); py++ {
		wy := (float64(py) + 0.5) / s
		for px := int(math.Floor(minX * s)); px <= int(math.Ceil(maxX*s)); px++ {
			wx := (float64(px) + 0.5) / s
			p := Vec2{wx, wy}
			t := 0.0
			if den > 1e-9 {
				t = clamp(p.Sub(a).Dot(ab)/den, 0, 1)
			}
			d := p.Sub(a.Add(ab.Mul(t))).Len()
			cov := clamp((radius-d)*s+0.5, 0, 1)
			c.blendPixel(px, py, col, cov)
		}
	}
}

func (c *Canvas) FillConicalCapsule(a, b Vec2, radiusA, radiusB float64, col color.RGBA) {
	if radiusA <= 0 && radiusB <= 0 {
		return
	}
	s := float64(c.Scale)
	rMax := math.Max(radiusA, radiusB)
	minX := math.Min(a.X, b.X) - rMax - 2/s
	maxX := math.Max(a.X, b.X) + rMax + 2/s
	minY := math.Min(a.Y, b.Y) - rMax - 2/s
	maxY := math.Max(a.Y, b.Y) + rMax + 2/s
	ab := b.Sub(a)
	den := ab.Dot(ab)
	for py := int(math.Floor(minY * s)); py <= int(math.Ceil(maxY*s)); py++ {
		wy := (float64(py) + 0.5) / s
		for px := int(math.Floor(minX * s)); px <= int(math.Ceil(maxX*s)); px++ {
			wx := (float64(px) + 0.5) / s
			p := Vec2{wx, wy}
			t := 0.0
			if den > 1e-9 {
				t = clamp(p.Sub(a).Dot(ab)/den, 0, 1)
			}
			r := lerp(radiusA, radiusB, t)
			d := p.Sub(a.Add(ab.Mul(t))).Len()
			c.blendPixel(px, py, col, clamp((r-d)*s+0.5, 0, 1))
		}
	}
}

func (c *Canvas) FillPolygon(points []Vec2, col color.RGBA) {
	if len(points) < 3 {
		return
	}
	s := float64(c.Scale)
	minX, maxX := points[0].X, points[0].X
	minY, maxY := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	for py := int(math.Floor(minY * s)); py <= int(math.Ceil(maxY*s)); py++ {
		wy := (float64(py) + 0.5) / s
		for px := int(math.Floor(minX * s)); px <= int(math.Ceil(maxX*s)); px++ {
			wx := (float64(px) + 0.5) / s
			if pointInPolygon(Vec2{wx, wy}, points) {
				c.blendPixel(px, py, col, 1)
			}
		}
	}
}

func pointInPolygon(p Vec2, poly []Vec2) bool {
	inside := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.Y > p.Y) != (b.Y > p.Y) &&
			p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
	}
	return inside
}

func (c *Canvas) FillTaperedPolyline(points []Vec2, widths []float64, col color.RGBA) {
	if len(points) < 2 || len(widths) != len(points) {
		return
	}
	left := make([]Vec2, len(points))
	right := make([]Vec2, len(points))
	for i, p := range points {
		var tangent Vec2
		if i == 0 {
			tangent = points[1].Sub(p)
		} else if i == len(points)-1 {
			tangent = p.Sub(points[i-1])
		} else {
			tangent = points[i+1].Sub(points[i-1])
		}
		n := tangent.Normalized().Perp().Mul(widths[i] * 0.5)
		left[i] = p.Add(n)
		right[i] = p.Sub(n)
	}
	poly := make([]Vec2, 0, len(points)*2)
	poly = append(poly, left...)
	for i := len(right) - 1; i >= 0; i-- {
		poly = append(poly, right[i])
	}
	c.FillPolygon(poly, col)
	c.FillCircle(points[0], widths[0]*0.5, col)
}

func (c *Canvas) Downsample() *image.RGBA {
	if c.Scale == 1 {
		return c.Img
	}
	out := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	s := c.Scale
	inv := 1.0 / float64(s*s)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			var r, g, b, a float64
			for sy := 0; sy < s; sy++ {
				for sx := 0; sx < s; sx++ {
					off := c.Img.PixOffset(x*s+sx, y*s+sy)
					r += float64(c.Img.Pix[off])
					g += float64(c.Img.Pix[off+1])
					b += float64(c.Img.Pix[off+2])
					a += float64(c.Img.Pix[off+3])
				}
			}
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(r * inv), G: uint8(g * inv),
				B: uint8(b * inv), A: uint8(a * inv),
			})
		}
	}
	return out
}

func (c *Canvas) SavePNG(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Downsample())
}
