package render

import (
	"image"
	"math"

	"routepalette/internal/colorlab"
)

type Point struct {
	X, Y float64
}

type Canvas struct {
	Img  *image.RGBA
	W, H int
	mask *image.Alpha
}

func NewCanvas(w, h int, bg colorlab.RGB) *Canvas {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := &Canvas{Img: img, W: w, H: h, mask: image.NewAlpha(image.Rect(0, 0, w, h))}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+0] = toByte(bg.R)
		img.Pix[i+1] = toByte(bg.G)
		img.Pix[i+2] = toByte(bg.B)
		img.Pix[i+3] = 255
	}
	return c
}

func toByte(v float64) uint8 {
	return uint8(math.Round(colorlab.Clamp01(v) * 255))
}

func (c *Canvas) blend(x, y int, col colorlab.RGB, alpha float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H || alpha <= 0 {
		return
	}
	i := c.Img.PixOffset(x, y)
	a := colorlab.Clamp01(alpha)
	inv := 1 - a
	c.Img.Pix[i+0] = uint8(float64(c.Img.Pix[i+0])*inv + float64(toByte(col.R))*a)
	c.Img.Pix[i+1] = uint8(float64(c.Img.Pix[i+1])*inv + float64(toByte(col.G))*a)
	c.Img.Pix[i+2] = uint8(float64(c.Img.Pix[i+2])*inv + float64(toByte(col.B))*a)
	c.Img.Pix[i+3] = 255
}

func (c *Canvas) FillRect(x, y, w, h float64, col colorlab.RGB) {
	c.FillRoundRect(x, y, w, h, 0, col, 1)
}

func (c *Canvas) FillRoundRect(x, y, w, h, radius float64, col colorlab.RGB, alpha float64) {
	if w <= 0 || h <= 0 {
		return
	}
	radius = math.Min(radius, math.Min(w, h)/2)
	x0, y0 := int(math.Floor(x))-1, int(math.Floor(y))-1
	x1, y1 := int(math.Ceil(x+w))+1, int(math.Ceil(y+h))+1
	cx, cy := x+w/2, y+h/2
	hw, hh := w/2-radius, h/2-radius
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			qx := math.Abs(float64(px)+0.5-cx) - hw
			qy := math.Abs(float64(py)+0.5-cy) - hh
			outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - radius
			cov := colorlab.Clamp01(0.5 - outside)
			if cov > 0 {
				c.blend(px, py, col, cov*alpha)
			}
		}
	}
}

func (c *Canvas) FillCircle(cx, cy, r float64, col colorlab.RGB) {
	x0, y0 := int(math.Floor(cx-r))-1, int(math.Floor(cy-r))-1
	x1, y1 := int(math.Ceil(cx+r))+1, int(math.Ceil(cy+r))+1
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			d := math.Hypot(float64(px)+0.5-cx, float64(py)+0.5-cy)
			cov := colorlab.Clamp01(r + 0.5 - d)
			if cov > 0 {
				c.blend(px, py, col, cov)
			}
		}
	}
}

func (c *Canvas) FillPolygon(points []Point, col colorlab.RGB) {
	if len(points) < 3 {
		return
	}
	minX, minY := points[0].X, points[0].Y
	maxX, maxY := points[0].X, points[0].Y
	for _, p := range points[1:] {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	const samples = 4
	for py := int(math.Floor(minY)) - 1; py <= int(math.Ceil(maxY))+1; py++ {
		for px := int(math.Floor(minX)) - 1; px <= int(math.Ceil(maxX))+1; px++ {
			hits := 0
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					x := float64(px) + (float64(sx)+0.5)/samples
					y := float64(py) + (float64(sy)+0.5)/samples
					if pointInPolygon(x, y, points) {
						hits++
					}
				}
			}
			if hits > 0 {
				c.blend(px, py, col, float64(hits)/float64(samples*samples))
			}
		}
	}
}

func pointInPolygon(x, y float64, points []Point) bool {
	inside := false
	j := len(points) - 1
	for i := 0; i < len(points); i++ {
		yi, yj := points[i].Y, points[j].Y
		if (yi > y) != (yj > y) &&
			x < (points[j].X-points[i].X)*(y-yi)/(yj-yi)+points[i].X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func (c *Canvas) StrokePath(points []Point, width float64, col colorlab.RGB, alpha float64, pattern []float64, phase float64) {
	if len(points) < 2 || width <= 0 {
		return
	}
	clear(c.mask.Pix)
	r := width / 2
	cumulative := 0.0
	for i := 0; i < len(points)-1; i++ {
		a, b := points[i], points[i+1]
		dx, dy := b.X-a.X, b.Y-a.Y
		length := math.Hypot(dx, dy)
		if length < 1e-6 {
			continue
		}
		ux, uy := dx/length, dy/length
		minX := int(math.Floor(math.Min(a.X, b.X)-r)) - 1
		maxX := int(math.Ceil(math.Max(a.X, b.X)+r)) + 1
		minY := int(math.Floor(math.Min(a.Y, b.Y)-r)) - 1
		maxY := int(math.Ceil(math.Max(a.Y, b.Y)+r)) + 1
		for py := minY; py <= maxY; py++ {
			for px := minX; px <= maxX; px++ {
				xf, yf := float64(px)+0.5, float64(py)+0.5
				t := ((xf-a.X)*ux + (yf-a.Y)*uy) / length
				t = colorlab.Clamp01(t)
				projx, projy := a.X+t*dx, a.Y+t*dy
				d := math.Hypot(xf-projx, yf-projy)
				lineCov := colorlab.Clamp01(r + 0.5 - d)
				if lineCov <= 0 {
					continue
				}
				var dashCov float64 = 1
				if len(pattern) > 0 {
					dashCov = patternCoverage(cumulative+t*length+phase, pattern)
				}
				cov := lineCov * dashCov
				if cov <= 0 {
					continue
				}
				idx := c.mask.PixOffset(px, py)
				if cov > float64(c.mask.Pix[idx])/255 {
					c.mask.Pix[idx] = toByte(cov)
				}
			}
		}
		cumulative += length
	}
	for py := 0; py < c.H; py++ {
		row := c.mask.Pix[py*c.mask.Stride : py*c.mask.Stride+c.W]
		for px, v := range row {
			if v > 0 {
				c.blend(px, py, col, float64(v)/255*alpha)
			}
		}
	}
}

func patternCoverage(s float64, pattern []float64) float64 {
	total := 0.0
	for _, n := range pattern {
		total += n
	}
	if total <= 0 {
		return 1
	}
	t := math.Mod(s, total)
	if t < 0 {
		t += total
	}
	for i, n := range pattern {
		if t < n {
			if i%2 == 0 {
				return 1
			}
			return 0
		}
		t -= n
	}
	return 0
}

func (c *Canvas) Line(points []Point, width float64, col colorlab.RGB, pattern []float64, phase float64) {
	c.StrokePath(points, width+4, colorlab.RGB{R: 0.075, G: 0.102, B: 0.133}, 0.20, pattern, phase)
	c.StrokePath(points, width, col, 1, pattern, phase)
}

func (c *Canvas) Image() *image.RGBA {
	return c.Img
}
