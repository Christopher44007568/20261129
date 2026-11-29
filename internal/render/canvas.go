package render

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const (
	Background  = 0x0b1018ff
	GridLine    = 0x16202cff
	TextWhite   = 0xe8edf2ff
	FrustumLine = 0x56c8ffff
	VisibleDot  = 0x59f0b8ff
	CulledDot   = 0x8a94a3ff
	FalseCull   = 0xff4d5eff
	FalseKeep   = 0xffb43bff
)

// Canvas is a simple RGBA surface with screen-space drawing primitives.
type Canvas struct {
	Image *image.RGBA
	W     int
	H     int
}

func New(width, height int) *Canvas {
	canvas := &Canvas{
		Image: image.NewRGBA(image.Rect(0, 0, width, height)),
		W:     width,
		H:     height,
	}
	canvas.Clear(Background)
	return canvas
}

func (c *Canvas) Clear(rgba uint32) {
	fill := unpack(rgba)
	bounds := c.Image.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := c.Image.PixOffset(x, y)
			c.Image.Pix[offset] = fill.R
			c.Image.Pix[offset+1] = fill.G
			c.Image.Pix[offset+2] = fill.B
			c.Image.Pix[offset+3] = 255
		}
	}
}

func unpack(value uint32) color.RGBA {
	return color.RGBA{
		R: uint8(value >> 24),
		G: uint8(value >> 16),
		B: uint8(value >> 8),
		A: 0xff,
	}
}

// HSV returns a saturated deterministic color from a hue in [0,1).
func HSV(hue, saturation, value float64) color.RGBA {
	h := math.Mod(hue, 1)
	if h < 0 {
		h++
	}
	i := int(h * 6)
	f := h*6 - float64(i)
	p := value * (1 - saturation)
	q := value * (1 - f*saturation)
	t := value * (1 - (1-f)*saturation)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = value, t, p
	case 1:
		r, g, b = q, value, p
	case 2:
		r, g, b = p, value, t
	case 3:
		r, g, b = p, q, value
	case 4:
		r, g, b = t, p, value
	default:
		r, g, b = value, p, q
	}
	return color.RGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: 255}
}

func (c *Canvas) Set(x, y int, fill color.Color) {
	if x >= 0 && y >= 0 && x < c.W && y < c.H {
		r, g, b, a := fill.RGBA()
		offset := c.Image.PixOffset(x, y)
		if a == 0 {
			return
		}
		if a == 0xffff {
			c.Image.Pix[offset] = uint8(r >> 8)
			c.Image.Pix[offset+1] = uint8(g >> 8)
			c.Image.Pix[offset+2] = uint8(b >> 8)
			c.Image.Pix[offset+3] = 255
			return
		}
		alpha := float64(a) / 0xffff
		c.Image.Pix[offset] = blend(c.Image.Pix[offset], uint8(r>>8), alpha)
		c.Image.Pix[offset+1] = blend(c.Image.Pix[offset+1], uint8(g>>8), alpha)
		c.Image.Pix[offset+2] = blend(c.Image.Pix[offset+2], uint8(b>>8), alpha)
		c.Image.Pix[offset+3] = 255
	}
}

func blend(dst, src uint8, alpha float64) uint8 {
	return uint8(float64(src)*alpha + float64(dst)*(1-alpha))
}

func (c *Canvas) FillRect(x, y, width, height int, fill color.Color) {
	for row := y; row < y+height; row++ {
		for col := x; col < x+width; col++ {
			c.Set(col, row, fill)
		}
	}
}

// DrawLine uses Bresenham's algorithm and clips implicitly in Set.
func (c *Canvas) DrawLine(x0, y0, x1, y1 int, stroke color.Color) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	errorValue := dx + dy
	for {
		c.Set(x0, y0, stroke)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * errorValue
		if e2 >= dy {
			errorValue += dy
			x0 += sx
		}
		if e2 <= dx {
			errorValue += dx
			y0 += sy
		}
	}
}

func (c *Canvas) DrawRect(x, y, width, height int, stroke color.Color) {
	c.DrawLine(x, y, x+width-1, y, stroke)
	c.DrawLine(x, y+height-1, x+width-1, y+height-1, stroke)
	c.DrawLine(x, y, x, y+height-1, stroke)
	c.DrawLine(x+width-1, y, x+width-1, y+height-1, stroke)
}

func (c *Canvas) DrawDiamond(cx, cy, radius int, fill color.Color) {
	for dy := -radius; dy <= radius; dy++ {
		span := radius - absInt(dy)
		for dx := -span; dx <= span; dx++ {
			c.Set(cx+dx, cy+dy, fill)
		}
	}
}

func (c *Canvas) DrawCircle(cx, cy, radius int, fill color.Color) {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy <= radius*radius {
				c.Set(cx+dx, cy+dy, fill)
			}
		}
	}
}

func (c *Canvas) Save(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, c.Image)
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
