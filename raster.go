package main

import "math"

type Color struct{ R, G, B, A float64 }

func RGB(r, g, b float64) Color { return Color{r, g, b, 1} }
func RGBA(r, g, b, a float64) Color {
	return Color{r, g, b, a}
}

func (c Color) Scale(s float64) Color { return Color{c.R * s, c.G * s, c.B * s, c.A} }

type Canvas struct {
	W, H int
	Pix  []float64
}

func NewCanvas(w, h int, bg Color) *Canvas {
	c := &Canvas{W: w, H: h, Pix: make([]float64, w*h*4)}
	for i := 0; i < w*h; i++ {
		c.Pix[i*4+0] = bg.R
		c.Pix[i*4+1] = bg.G
		c.Pix[i*4+2] = bg.B
		c.Pix[i*4+3] = bg.A
	}
	return c
}

func (c *Canvas) blend(x, y int, col Color, cov float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H || cov <= 0 {
		return
	}
	a := col.A * cov
	if a <= 0 {
		return
	}
	i := (y*c.W + x) * 4
	ia := 1 - a
	c.Pix[i+0] = col.R*a + c.Pix[i+0]*ia
	c.Pix[i+1] = col.G*a + c.Pix[i+1]*ia
	c.Pix[i+2] = col.B*a + c.Pix[i+2]*ia
	c.Pix[i+3] = a + c.Pix[i+3]*ia
}

func (c *Canvas) disc(cx, cy, r float64, col Color) {
	x0 := int(math.Floor(cx - r - 1))
	x1 := int(math.Ceil(cx + r + 1))
	y0 := int(math.Floor(cy - r - 1))
	y1 := int(math.Ceil(cy + r + 1))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			cov := r + 0.5 - d
			if cov > 1 {
				cov = 1
			}
			c.blend(x, y, col, cov)
		}
	}
}

func (c *Canvas) line(x0, y0, x1, y1, w float64, col Color) {
	c.stampLine(x0, y0, x1, y1, w, col, nil)
}

func (c *Canvas) dashLine(x0, y0, x1, y1, w float64, col Color, pat []float64) {
	c.stampLine(x0, y0, x1, y1, w, col, pat)
}

func (c *Canvas) stampLine(x0, y0, x1, y1, w float64, col Color, pat []float64) {
	dx, dy := x1-x0, y1-y0
	length := math.Hypot(dx, dy)
	if length < 1e-9 {
		c.disc(x0, y0, w/2, col)
		return
	}
	ux, uy := dx/length, dy/length
	step := w * 0.3
	if step < 0.7 {
		step = 0.7
	}
	plen := 0.0
	for _, p := range pat {
		plen += p
	}
	for s := 0.0; s <= length; s += step {
		on := true
		if plen > 0 {
			m := math.Mod(s, plen)
			acc := 0.0
			on = false
			for i, p := range pat {
				acc += p
				if m < acc {
					on = i%2 == 0
					break
				}
			}
		}
		if on {
			c.disc(x0+ux*s, y0+uy*s, w/2, col)
		}
	}
}

func (c *Canvas) rect(x0, y0, x1, y1 float64, col Color) {
	ix0, ix1 := int(math.Round(x0)), int(math.Round(x1))
	iy0, iy1 := int(math.Round(y0)), int(math.Round(y1))
	for y := iy0; y < iy1; y++ {
		for x := ix0; x < ix1; x++ {
			c.blend(x, y, col, 1)
		}
	}
}
