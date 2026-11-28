package main

import (
	"image"
	"math"
)

// Canvas draws in logical coordinates and keeps a 2x buffer for inexpensive
// antialiasing. No external graphics package is used.
type Canvas struct {
	W, H int
	SS   int
	pix  []RGBA
}

func NewCanvas(w, h int) *Canvas {
	c := &Canvas{W: w, H: h, SS: 2}
	c.pix = make([]RGBA, w*c.SS*h*c.SS)
	for i := range c.pix {
		c.pix[i] = rgba(0, 0, 0, 255)
	}
	return c
}

func (c *Canvas) hiW() int { return c.W * c.SS }
func (c *Canvas) hiH() int { return c.H * c.SS }

func (c *Canvas) blendHi(x, y int, color RGBA, coverage float64) {
	if x < 0 || y < 0 || x >= c.hiW() || y >= c.hiH() || coverage <= 0 {
		return
	}
	i := y*c.hiW() + x
	dst := c.pix[i]
	a := coverage * float64(color.A) / 255
	c.pix[i] = dst.Blend(color, a)
}

func (c *Canvas) blend(x, y int, color RGBA, coverage float64) {
	if coverage <= 0 {
		return
	}
	cx, cy := float64(x)+0.5, float64(y)+0.5
	hiX, hiY := int(cx*float64(c.SS)), int(cy*float64(c.SS))
	for oy := 0; oy < c.SS; oy++ {
		for ox := 0; ox < c.SS; ox++ {
			c.blendHi(hiX+ox, hiY+oy, color, coverage)
		}
	}
}

func (c *Canvas) Fill(color RGBA) {
	for i := range c.pix {
		c.pix[i] = color
	}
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

// FillRect paints an antialiased rectangle in logical coordinates.
func (c *Canvas) FillRect(x, y, w, h float64, color RGBA) {
	x0, y0 := int(math.Floor(x*float64(c.SS))), int(math.Floor(y*float64(c.SS)))
	x1, y1 := int(math.Ceil((x+w)*float64(c.SS))), int(math.Ceil((y+h)*float64(c.SS)))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			c.blendHi(px, py, color, 1)
		}
	}
}

func sdRoundRect(px, py, cx, cy, hw, hh, r float64) float64 {
	qx := math.Abs(px-cx) - hw + r
	qy := math.Abs(py-cy) - hh + r
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - r
}

// RoundRect draws a filled rounded rectangle with one-pixel antialiasing.
func (c *Canvas) RoundRect(x, y, w, h, r float64, color RGBA) {
	cx, cy := x+w/2, y+h/2
	hw, hh := w/2, h/2
	x0, y0 := int(math.Floor(x*float64(c.SS)))-2, int(math.Floor(y*float64(c.SS)))-2
	x1, y1 := int(math.Ceil((x+w)*float64(c.SS)))+2, int(math.Ceil((y+h)*float64(c.SS)))+2
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			lx := (float64(px) + 0.5) / float64(c.SS)
			ly := (float64(py) + 0.5) / float64(c.SS)
			d := sdRoundRect(lx, ly, cx, cy, hw, hh, r)
			c.blendHi(px, py, color, clamp01(0.5-d*float64(c.SS)))
		}
	}
}

// StrokeRoundRect outlines a rounded rectangle.
func (c *Canvas) StrokeRoundRect(x, y, w, h, r, width float64, color RGBA) {
	cx, cy := x+w/2, y+h/2
	hw, hh := w/2, h/2
	x0, y0 := int(math.Floor((x-width)*float64(c.SS)))-2, int(math.Floor((y-width)*float64(c.SS)))-2
	x1, y1 := int(math.Ceil((x+w+width)*float64(c.SS)))+2, int(math.Ceil((y+h+width)*float64(c.SS)))+2
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			lx := (float64(px) + 0.5) / float64(c.SS)
			ly := (float64(py) + 0.5) / float64(c.SS)
			d := math.Abs(sdRoundRect(lx, ly, cx, cy, hw, hh, r)) - width/2
			c.blendHi(px, py, color, clamp01(0.5-d*float64(c.SS)))
		}
	}
}

func (c *Canvas) Circle(cx, cy, radius float64, color RGBA) {
	c.ellipse(cx, cy, radius, radius, color, 0)
}

func (c *Canvas) Ring(cx, cy, radius, width float64, color RGBA) {
	c.ellipse(cx, cy, radius, radius, color, width)
}

func (c *Canvas) Ellipse(cx, cy, rx, ry float64, color RGBA) {
	c.ellipse(cx, cy, rx, ry, color, 0)
}

func (c *Canvas) ellipse(cx, cy, rx, ry float64, color RGBA, stroke float64) {
	x0 := int(math.Floor((cx - rx - stroke - 2) * float64(c.SS)))
	x1 := int(math.Ceil((cx + rx + stroke + 2) * float64(c.SS)))
	y0 := int(math.Floor((cy - ry - stroke - 2) * float64(c.SS)))
	y1 := int(math.Ceil((cy + ry + stroke + 2) * float64(c.SS)))
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			lx := (float64(px) + 0.5) / float64(c.SS)
			ly := (float64(py) + 0.5) / float64(c.SS)
			dx := (lx - cx) / math.Max(rx, 0.001)
			dy := (ly - cy) / math.Max(ry, 0.001)
			d := (math.Sqrt(dx*dx+dy*dy) - 1) * math.Min(rx, ry)
			if stroke > 0 {
				d = math.Abs(d) - stroke/2
			}
			c.blendHi(px, py, color, clamp01(0.5-d*float64(c.SS)))
		}
	}
}

func pointSegmentDistance(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	den := dx*dx + dy*dy
	t := 0.0
	if den > 0 {
		t = ((px-ax)*dx + (py-ay)*dy) / den
		t = math.Max(0, math.Min(1, t))
	}
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

func (c *Canvas) Line(x1, y1, x2, y2, width float64, color RGBA) {
	minX := math.Min(x1, x2) - width
	maxX := math.Max(x1, x2) + width
	minY := math.Min(y1, y2) - width
	maxY := math.Max(y1, y2) + width
	for py := int(math.Floor(minY * float64(c.SS))); py <= int(math.Ceil(maxY*float64(c.SS))); py++ {
		for px := int(math.Floor(minX * float64(c.SS))); px <= int(math.Ceil(maxX*float64(c.SS))); px++ {
			lx := (float64(px) + 0.5) / float64(c.SS)
			ly := (float64(py) + 0.5) / float64(c.SS)
			d := pointSegmentDistance(lx, ly, x1, y1, x2, y2) - width/2
			c.blendHi(px, py, color, clamp01(0.5-d*float64(c.SS)))
		}
	}
}

func bezierPoint(p0, p1, p2, p3 [2]float64, t float64) [2]float64 {
	u := 1 - t
	return [2]float64{
		u*u*u*p0[0] + 3*u*u*t*p1[0] + 3*u*t*t*p2[0] + t*t*t*p3[0],
		u*u*u*p0[1] + 3*u*u*t*p1[1] + 3*u*t*t*p2[1] + t*t*t*p3[1],
	}
}

func (c *Canvas) Polyline(points [][2]float64, width float64, color RGBA) {
	for i := 1; i < len(points); i++ {
		c.Line(points[i-1][0], points[i-1][1], points[i][0], points[i][1], width, color)
	}
}

// Bezier draws a cubic curve. When dash is positive, the path is split into
// dash-length segments separated by equal gaps.
func (c *Canvas) Bezier(p0, p1, p2, p3 [2]float64, width float64, color RGBA, dash float64) {
	const steps = 72
	points := make([][2]float64, 0, steps+1)
	for i := 0; i <= steps; i++ {
		points = append(points, bezierPoint(p0, p1, p2, p3, float64(i)/steps))
	}
	if dash <= 0 {
		c.Polyline(points, width, color)
		return
	}
	draw := true
	remaining := dash
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		segLen := math.Hypot(b[0]-a[0], b[1]-a[1])
		pos := 0.0
		for pos < segLen {
			run := math.Min(remaining, segLen-pos)
			if draw {
				t0, t1 := pos/segLen, (pos+run)/segLen
				ax, ay := a[0]+(b[0]-a[0])*t0, a[1]+(b[1]-a[1])*t0
				bx, by := a[0]+(b[0]-a[0])*t1, a[1]+(b[1]-a[1])*t1
				c.Line(ax, ay, bx, by, width, color)
			}
			pos += run
			remaining -= run
			if remaining <= 0.001 {
				draw = !draw
				remaining = dash
			}
		}
	}
}

func (c *Canvas) Image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	ss := c.SS
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			var r, g, b, a int
			for oy := 0; oy < ss; oy++ {
				for ox := 0; ox < ss; ox++ {
					p := c.pix[(y*ss+oy)*c.hiW()+x*ss+ox]
					r += int(p.R)
					g += int(p.G)
					b += int(p.B)
					a += int(p.A)
				}
			}
			n := ss * ss
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(r / n)
			img.Pix[i+1] = uint8(g / n)
			img.Pix[i+2] = uint8(b / n)
			img.Pix[i+3] = uint8(a / n)
		}
	}
	return img
}
