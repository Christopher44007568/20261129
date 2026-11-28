package main

import (
	"image"
	"image/color"
	"math"
)

// Color aliases color.RGBA for brevity.
type Color = color.RGBA

func rgb(r, g, b uint8) Color {
	return Color{R: r, G: g, B: b, A: 0xff}
}

var (
	colBg       = rgb(0x18, 0x1c, 0x24)
	colPanel    = rgb(0x22, 0x28, 0x33)
	colGrid     = rgb(0x3a, 0x42, 0x52)
	colText     = rgb(0xd8, 0xde, 0xe8)
	colDim      = rgb(0x8a, 0x93, 0xa5)
	colOK       = rgb(0x4c, 0xc2, 0x6e)
	colBad      = rgb(0xe0, 0x54, 0x54)
	colWarn     = rgb(0xe6, 0xb3, 0x4d)
	colBody     = rgb(0x6f, 0xa8, 0xdc)
	colArm      = rgb(0xf0, 0xd0, 0x60)
	colGround   = rgb(0x44, 0x4c, 0x5e)
	colSeamMark = rgb(0xe0, 0x54, 0x54)
)

// Canvas is a thin drawing helper over image.RGBA.
type Canvas struct {
	img *image.RGBA
}

func newCanvas(w, h int, bg Color) *Canvas {
	c := &Canvas{img: image.NewRGBA(image.Rect(0, 0, w, h))}
	c.fillRect(0, 0, w, h, bg)
	return c
}

func (c *Canvas) set(x, y int, col Color) {
	if image.Pt(x, y).In(c.img.Rect) {
		c.img.SetRGBA(x, y, col)
	}
}

func (c *Canvas) fillRect(x, y, w, h int, col Color) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.set(i, j, col)
		}
	}
}

func (c *Canvas) line(x0, y0, x1, y1 int, col Color) {
	dx := int(math.Abs(float64(x1 - x0)))
	dy := -int(math.Abs(float64(y1 - y0)))
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		c.set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// thickLine draws a line with a square brush of the given radius.
func (c *Canvas) thickLine(x0, y0, x1, y1, r int, col Color) {
	steps := int(math.Hypot(float64(x1-x0), float64(y1-y0))) * 2
	if steps < 1 {
		steps = 1
	}
	for s := 0; s <= steps; s++ {
		u := float64(s) / float64(steps)
		x := x0 + int(math.Round(float64(x1-x0)*u))
		y := y0 + int(math.Round(float64(y1-y0)*u))
		c.fillRect(x-r, y-r, 2*r+1, 2*r+1, col)
	}
}

func (c *Canvas) fillCircle(cx, cy, r int, col Color) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				c.set(cx+x, cy+y, col)
			}
		}
	}
}

func (c *Canvas) circle(cx, cy, r int, col Color) {
	for a := 0.0; a < 360; a += 0.5 {
		rad := a * math.Pi / 180
		c.set(cx+int(math.Round(float64(r)*math.Cos(rad))), cy+int(math.Round(float64(r)*math.Sin(rad))), col)
	}
}

// blit copies src onto c with the top-left corner at (x, y).
func (c *Canvas) blit(src *Canvas, x, y int) {
	b := src.img.Bounds()
	for j := 0; j < b.Dy(); j++ {
		for i := 0; i < b.Dx(); i++ {
			c.set(x+i, y+j, src.img.RGBAAt(b.Min.X+i, b.Min.Y+j))
		}
	}
}
