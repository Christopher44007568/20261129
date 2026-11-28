package main

import (
	"image"
	"image/color"
	"math"
)

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func alpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

type Canvas struct {
	W, H int
	Pix  []color.RGBA
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{W: w, H: h, Pix: make([]color.RGBA, w*h)}
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix[y*c.W+x] = col
}

func (c *Canvas) Blend(x, y int, over color.RGBA) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	a := float64(over.A) / 255
	i := y*c.W + x
	base := c.Pix[i]
	c.Pix[i] = color.RGBA{
		R: uint8(float64(over.R)*a + float64(base.R)*(1-a)),
		G: uint8(float64(over.G)*a + float64(base.G)*(1-a)),
		B: uint8(float64(over.B)*a + float64(base.B)*(1-a)),
		A: 255,
	}
}

func (c *Canvas) FillRect(x, y, w, h int, col color.RGBA) {
	for py := max(0, y); py < min(c.H, y+h); py++ {
		for px := max(0, x); px < min(c.W, x+w); px++ {
			c.Blend(px, py, col)
		}
	}
}

func (c *Canvas) DrawBackdrop() {
	cx, cy := 0.46*float64(c.W), 0.45*float64(c.H)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			dx := (float64(x) - cx) / float64(c.W)
			dy := (float64(y) - cy) / float64(c.H)
			fall := math.Max(0, 1-math.Sqrt(dx*dx+dy*dy)*1.45)
			scan := 1 + 0.025*math.Sin(float64(y)*0.09)
			c.Pix[y*c.W+x] = color.RGBA{
				R: uint8((7 + 9*fall) * scan),
				G: uint8((9 + 11*fall) * scan),
				B: uint8((15 + 18*fall) * scan),
				A: 255,
			}
		}
	}
}

func (c *Canvas) DrawGrid(spacing int, minor, major color.RGBA) {
	for x := spacing; x < c.W; x += spacing {
		col := minor
		width := 1
		if (x/spacing)%5 == 0 {
			col, width = major, 2
		}
		for y := 0; y < c.H; y++ {
			for k := 0; k < width; k++ {
				c.Blend(x+k, y, col)
			}
		}
	}
	for y := spacing; y < c.H; y += spacing {
		col := minor
		width := 1
		if (y/spacing)%5 == 0 {
			col, width = major, 2
		}
		for x := 0; x < c.W; x++ {
			for k := 0; k < width; k++ {
				c.Blend(x, y+k, col)
			}
		}
	}
}

func (c *Canvas) DrawText(x, y int, s string, scale int, col color.RGBA) {
	cursor := x
	for _, r := range s {
		for gy := 0; gy < 7; gy++ {
			for gx := 0; gx < 5; gx++ {
				if !glyphPixel(r, gx, gy) {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						c.Blend(cursor+gx*scale+sx, y+gy*scale+sy, col)
					}
				}
			}
		}
		cursor += 6 * scale
	}
}

func (c *Canvas) DrawTextShadow(x, y int, s string, scale int, col color.RGBA) {
	sh := color.RGBA{0, 0, 0, 180}
	c.DrawText(x+scale, y+scale, s, scale, sh)
	c.DrawText(x, y, s, scale, col)
}

func pointInConvexQuad(q [4]Vec2, p Vec2) bool {
	sign := 0.0
	for i := 0; i < 4; i++ {
		a, b := q[i], q[(i+1)%4]
		cross := (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
		if math.Abs(cross) < 1e-9 {
			continue
		}
		if sign == 0 {
			sign = cross
		} else if (cross > 0) != (sign > 0) {
			return false
		}
	}
	return sign != 0
}

func quadBounds(q [4]Vec2) (int, int, int, int) {
	minX, minY := q[0].X, q[0].Y
	maxX, maxY := q[0].X, q[0].Y
	for _, p := range q[1:] {
		minX = math.Min(minX, p.X)
		minY = math.Min(minY, p.Y)
		maxX = math.Max(maxX, p.X)
		maxY = math.Max(maxY, p.Y)
	}
	return int(math.Floor(minX)), int(math.Floor(minY)),
		int(math.Ceil(maxX)), int(math.Ceil(maxY))
}

func (c *Canvas) FillConvexQuad(q [4]Vec2, col color.RGBA) {
	x0, y0, x1, y1 := quadBounds(q)
	for y := max(0, y0); y <= min(c.H-1, y1); y++ {
		for x := max(0, x0); x <= min(c.W-1, x1); x++ {
			if pointInConvexQuad(q, Vec2{float64(x) + 0.5, float64(y) + 0.5}) {
				c.Blend(x, y, col)
			}
		}
	}
}

func segmentDistanceSq(p, a, b Vec2) float64 {
	ab := b.Sub(a)
	ap := p.Sub(a)
	den := ab.X*ab.X + ab.Y*ab.Y
	t := 0.0
	if den > 1e-12 {
		t = (ap.X*ab.X + ap.Y*ab.Y) / den
		t = math.Max(0, math.Min(1, t))
	}
	d := p.Sub(a.Add(ab.Scale(t)))
	return d.X*d.X + d.Y*d.Y
}

func (c *Canvas) StrokeQuad(q [4]Vec2, width float64, col color.RGBA) {
	x0, y0, x1, y1 := quadBounds(q)
	pad := int(math.Ceil(width*0.5)) + 1
	r2 := width * width * 0.25
	for y := max(0, y0-pad); y <= min(c.H-1, y1+pad); y++ {
		for x := max(0, x0-pad); x <= min(c.W-1, x1+pad); x++ {
			p := Vec2{float64(x) + 0.5, float64(y) + 0.5}
			near := false
			for i := 0; i < 4; i++ {
				if segmentDistanceSq(p, q[i], q[(i+1)%4]) <= r2 {
					near = true
					break
				}
			}
			if near {
				c.Blend(x, y, col)
			}
		}
	}
}

func (c *Canvas) Downsample(scale int) *image.RGBA {
	w, h := c.W/scale, c.H/scale
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	n := float64(scale * scale)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b float64
			for sy := 0; sy < scale; sy++ {
				for sx := 0; sx < scale; sx++ {
					p := c.Pix[(y*scale+sy)*c.W+(x*scale+sx)]
					r += float64(p.R)
					g += float64(p.G)
					b += float64(p.B)
				}
			}
			i := out.PixOffset(x, y)
			out.Pix[i+0] = uint8(math.Round(r / n))
			out.Pix[i+1] = uint8(math.Round(g / n))
			out.Pix[i+2] = uint8(math.Round(b / n))
			out.Pix[i+3] = 255
		}
	}
	return out
}
