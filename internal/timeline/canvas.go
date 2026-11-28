package timeline

import (
	"image"
	"image/color"
	"math"
	"strings"
)

type Canvas struct {
	width  int
	height int
	ss     int
	img    *image.RGBA
}

func NewCanvas(width, height, supersample int) *Canvas {
	if supersample < 1 {
		supersample = 1
	}
	return &Canvas{
		width:  width,
		height: height,
		ss:     supersample,
		img:    image.NewRGBA(image.Rect(0, 0, width*supersample, height*supersample)),
	}
}

func (c *Canvas) Size() (int, int) { return c.width, c.height }

func (c *Canvas) FillAll(col color.RGBA) {
	for i := 0; i < len(c.img.Pix); i += 4 {
		c.img.Pix[i+0] = col.R
		c.img.Pix[i+1] = col.G
		c.img.Pix[i+2] = col.B
		c.img.Pix[i+3] = 255
	}
}

func (c *Canvas) VerticalGradient(r Rect, top, bottom color.RGBA) {
	x0 := int(math.Round(r.X * float64(c.ss)))
	x1 := int(math.Round(r.Right() * float64(c.ss)))
	y0 := int(math.Round(r.Y * float64(c.ss)))
	y1 := int(math.Round(r.Bottom() * float64(c.ss)))
	rows := max(1, y1-y0)
	for y := y0; y < y1; y++ {
		t := float64(y-y0) / float64(rows-1)
		col := color.RGBA{
			R: uint8(lerp(float64(top.R), float64(bottom.R), t)),
			G: uint8(lerp(float64(top.G), float64(bottom.G), t)),
			B: uint8(lerp(float64(top.B), float64(bottom.B), t)),
			A: 255,
		}
		for x := x0; x < x1; x++ {
			c.setPhysical(x, y, col)
		}
	}
}

func (c *Canvas) FillRect(r Rect, col color.RGBA) {
	x0 := int(math.Floor(r.X * float64(c.ss)))
	y0 := int(math.Floor(r.Y * float64(c.ss)))
	x1 := int(math.Ceil(r.Right() * float64(c.ss)))
	y1 := int(math.Ceil(r.Bottom() * float64(c.ss)))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.blendPhysical(x, y, col)
		}
	}
}

func (c *Canvas) FillRoundRect(r Rect, radius float64, col color.RGBA) {
	c.fillRoundRect(r, radius, col)
}

func (c *Canvas) fillRoundRect(r Rect, radius float64, col color.RGBA) {
	scale := float64(c.ss)
	x0 := int(math.Floor(r.X * scale))
	y0 := int(math.Floor(r.Y * scale))
	x1 := int(math.Ceil(r.Right() * scale))
	y1 := int(math.Ceil(r.Bottom() * scale))
	rr := radius * scale
	rp := Rect{X: r.X * scale, Y: r.Y * scale, W: r.W * scale, H: r.H * scale}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if insideRoundRect(float64(x)+0.5, float64(y)+0.5, rp, rr) {
				c.blendPhysical(x, y, col)
			}
		}
	}
}

func (c *Canvas) StrokeRoundRect(r Rect, radius, width float64, col color.RGBA) {
	scale := float64(c.ss)
	x0 := int(math.Floor(r.X * scale))
	y0 := int(math.Floor(r.Y * scale))
	x1 := int(math.Ceil(r.Right() * scale))
	y1 := int(math.Ceil(r.Bottom() * scale))
	rr := radius * scale
	outer := Rect{X: r.X * scale, Y: r.Y * scale, W: r.W * scale, H: r.H * scale}
	inner := Rect{
		X: outer.X + width*scale,
		Y: outer.Y + width*scale,
		W: outer.W - 2*width*scale,
		H: outer.H - 2*width*scale,
	}
	innerRadius := math.Max(0, rr-width*scale)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			if insideRoundRect(px, py, outer, rr) && !insideRoundRect(px, py, inner, innerRadius) {
				c.blendPhysical(x, y, col)
			}
		}
	}
}

func (c *Canvas) Line(a, b Vec2, width float64, col color.RGBA) {
	scale := float64(c.ss)
	ax, ay := a.X*scale, a.Y*scale
	bx, by := b.X*scale, b.Y*scale
	half := width * scale / 2
	x0 := int(math.Floor(math.Min(ax, bx) - half - 2))
	x1 := int(math.Ceil(math.Max(ax, bx) + half + 2))
	y0 := int(math.Floor(math.Min(ay, by) - half - 2))
	y1 := int(math.Ceil(math.Max(ay, by) + half + 2))
	limit := half * half
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			if distanceToSegmentSq(px, py, ax, ay, bx, by) <= limit {
				c.blendPhysical(x, y, col)
			}
		}
	}
}

func (c *Canvas) Polyline(points []Vec2, width float64, col color.RGBA) {
	for i := 1; i < len(points); i++ {
		c.Line(points[i-1], points[i], width, col)
	}
}

func (c *Canvas) DashedLine(a, b Vec2, width, dash, gap float64, col color.RGBA) {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := math.Hypot(dx, dy)
	if length <= 0 || dash <= 0 {
		return
	}
	ux, uy := dx/length, dy/length
	for pos := 0.0; pos < length; pos += dash + gap {
		end := math.Min(length, pos+dash)
		p0 := Vec2{X: a.X + ux*pos, Y: a.Y + uy*pos}
		p1 := Vec2{X: a.X + ux*end, Y: a.Y + uy*end}
		c.Line(p0, p1, width, col)
	}
}

func (c *Canvas) Circle(center Vec2, radius float64, col color.RGBA) {
	c.Ring(center, radius, radius, col)
}

func (c *Canvas) Ring(center Vec2, radius, width float64, col color.RGBA) {
	c.ring(center, radius, width, col)
}

func (c *Canvas) ring(center Vec2, radius, width float64, col color.RGBA) {
	scale := float64(c.ss)
	cx, cy := center.X*scale, center.Y*scale
	ro := radius * scale
	ri := math.Max(0, ro-width*scale)
	x0 := int(math.Floor(cx - ro - 1))
	x1 := int(math.Ceil(cx + ro + 1))
	y0 := int(math.Floor(cy - ro - 1))
	y1 := int(math.Ceil(cy + ro + 1))
	ro2, ri2 := ro*ro, ri*ri
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d2 := dx*dx + dy*dy
			if d2 <= ro2 && d2 >= ri2 {
				c.blendPhysical(x, y, col)
			}
		}
	}
}

func (c *Canvas) Diamond(center Vec2, radius float64, col color.RGBA) {
	pts := []Vec2{
		{X: center.X, Y: center.Y - radius},
		{X: center.X + radius, Y: center.Y},
		{X: center.X, Y: center.Y + radius},
		{X: center.X - radius, Y: center.Y},
	}
	c.Polygon(pts, col)
}

func (c *Canvas) Polygon(points []Vec2, col color.RGBA) {
	if len(points) < 3 {
		return
	}
	scale := float64(c.ss)
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	physical := make([]Vec2, len(points))
	for i, p := range points {
		physical[i] = Vec2{X: p.X * scale, Y: p.Y * scale}
		minX = math.Min(minX, physical[i].X)
		maxX = math.Max(maxX, physical[i].X)
		minY = math.Min(minY, physical[i].Y)
		maxY = math.Max(maxY, physical[i].Y)
	}
	x0 := int(math.Floor(minX))
	x1 := int(math.Ceil(maxX))
	y0 := int(math.Floor(minY))
	y1 := int(math.Ceil(maxY))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pointInPolygon(float64(x)+0.5, float64(y)+0.5, physical) {
				c.blendPhysical(x, y, col)
			}
		}
	}
}

func (c *Canvas) Text(x, y float64, scale int, col color.RGBA, text string) {
	text = strings.ToUpper(text)
	for _, r := range text {
		g := GlyphRows(r)
		for row, bits := range g {
			for colIndex, bit := range bits {
				if bit != '1' {
					continue
				}
				c.FillRect(
					Rect{
						X: x + float64(colIndex*scale),
						Y: y + float64(row*scale),
						W: float64(scale),
						H: float64(scale),
					},
					col,
				)
			}
		}
		x += float64(6 * scale)
	}
}

func (c *Canvas) TextRight(right, y float64, scale int, col color.RGBA, text string) {
	c.Text(right-float64(TextWidth(strings.ToUpper(text), scale)), y, scale, col, text)
}

func (c *Canvas) TextCenter(centerX, y float64, scale int, col color.RGBA, text string) {
	c.Text(centerX-float64(TextWidth(strings.ToUpper(text), scale))/2, y, scale, col, text)
}

func (c *Canvas) Finish() *image.RGBA {
	if c.ss == 1 {
		out := image.NewRGBA(image.Rect(0, 0, c.width, c.height))
		copy(out.Pix, c.img.Pix)
		return out
	}
	out := image.NewRGBA(image.Rect(0, 0, c.width, c.height))
	n := uint32(c.ss * c.ss)
	for y := 0; y < c.height; y++ {
		for x := 0; x < c.width; x++ {
			var rs, gs, bs uint32
			for sy := 0; sy < c.ss; sy++ {
				for sx := 0; sx < c.ss; sx++ {
					i := c.img.PixOffset(x*c.ss+sx, y*c.ss+sy)
					rs += uint32(c.img.Pix[i+0])
					gs += uint32(c.img.Pix[i+1])
					bs += uint32(c.img.Pix[i+2])
				}
			}
			i := out.PixOffset(x, y)
			out.Pix[i+0] = uint8(rs / n)
			out.Pix[i+1] = uint8(gs / n)
			out.Pix[i+2] = uint8(bs / n)
			out.Pix[i+3] = 255
		}
	}
	return out
}

func (c *Canvas) setPhysical(x, y int, col color.RGBA) {
	if !image.Pt(x, y).In(c.img.Bounds()) {
		return
	}
	i := c.img.PixOffset(x, y)
	c.img.Pix[i+0] = col.R
	c.img.Pix[i+1] = col.G
	c.img.Pix[i+2] = col.B
	c.img.Pix[i+3] = 255
}

func (c *Canvas) blendPhysical(x, y int, col color.RGBA) {
	if !image.Pt(x, y).In(c.img.Bounds()) || col.A == 0 {
		return
	}
	a := float64(col.A) / 255
	i := c.img.PixOffset(x, y)
	c.img.Pix[i+0] = uint8(float64(col.R)*a + float64(c.img.Pix[i+0])*(1-a))
	c.img.Pix[i+1] = uint8(float64(col.G)*a + float64(c.img.Pix[i+1])*(1-a))
	c.img.Pix[i+2] = uint8(float64(col.B)*a + float64(c.img.Pix[i+2])*(1-a))
	c.img.Pix[i+3] = 255
}

func insideRoundRect(px, py float64, r Rect, radius float64) bool {
	radius = math.Min(radius, math.Min(r.W, r.H)/2)
	qx := math.Abs(px-r.Center().X) - (r.W/2 - radius)
	qy := math.Abs(py-r.Center().Y) - (r.H/2 - radius)
	qx = math.Max(qx, 0)
	qy = math.Max(qy, 0)
	return qx*qx+qy*qy <= radius*radius
}

func distanceToSegmentSq(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	if dx == 0 && dy == 0 {
		x, y := px-ax, py-ay
		return x*x + y*y
	}
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = clamp(t, 0, 1)
	x, y := px-(ax+t*dx), py-(ay+t*dy)
	return x*x + y*y
}

func pointInPolygon(px, py float64, poly []Vec2) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		yi, yj := poly[i].Y, poly[j].Y
		if (yi > py) != (yj > py) {
			x := (poly[j].X-poly[i].X)*(py-yi)/(yj-yi) + poly[i].X
			if px < x {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

func WithAlpha(col color.RGBA, alpha uint8) color.RGBA {
	col.A = alpha
	return col
}

func HexColor(rgb uint32, alpha uint8) color.RGBA {
	return color.RGBA{
		R: uint8(rgb >> 16),
		G: uint8(rgb >> 8),
		B: uint8(rgb),
		A: alpha,
	}
}
