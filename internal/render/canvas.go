package render

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
)

type Rect struct {
	X, Y, W, H int
}

func (r Rect) Inset(n int) Rect {
	return Rect{X: r.X + n, Y: r.Y + n, W: r.W - 2*n, H: r.H - 2*n}
}

func (r Rect) CenterX() int { return r.X + r.W/2 }
func (r Rect) CenterY() int { return r.Y + r.H/2 }

type Canvas struct {
	Img *image.RGBA
	W   int
	H   int
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h)), W: w, H: h}
}

func RGB(hex uint32) color.RGBA {
	return color.RGBA{
		R: uint8(hex >> 16),
		G: uint8(hex >> 8),
		B: uint8(hex),
		A: 255,
	}
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x >= 0 && x < c.W && y >= 0 && y < c.H {
		c.Img.SetRGBA(x, y, col)
	}
}

func (c *Canvas) Fill(col color.RGBA) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			c.Img.SetRGBA(x, y, col)
		}
	}
}

func (c *Canvas) FillRect(r Rect, col color.RGBA) {
	x0, y0 := max(0, r.X), max(0, r.Y)
	x1, y1 := min(c.W, r.X+r.W), min(c.H, r.Y+r.H)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.Img.SetRGBA(x, y, col)
		}
	}
}

func (c *Canvas) VGradient(r Rect, top, bottom color.RGBA) {
	if r.H <= 0 {
		return
	}
	for y := max(0, r.Y); y < min(c.H, r.Y+r.H); y++ {
		t := float64(y-r.Y) / float64(r.H)
		col := mix(top, bottom, t)
		for x := max(0, r.X); x < min(c.W, r.X+r.W); x++ {
			c.Img.SetRGBA(x, y, col)
		}
	}
}

func (c *Canvas) StrokeRect(r Rect, width int, col color.RGBA) {
	c.FillRect(Rect{X: r.X, Y: r.Y, W: r.W, H: width}, col)
	c.FillRect(Rect{X: r.X, Y: r.Y + r.H - width, W: r.W, H: width}, col)
	c.FillRect(Rect{X: r.X, Y: r.Y, W: width, H: r.H}, col)
	c.FillRect(Rect{X: r.X + r.W - width, Y: r.Y, W: width, H: r.H}, col)
}

func (c *Canvas) DashedRect(r Rect, width, dash int, col color.RGBA) {
	if dash < 2 {
		dash = 5
	}
	for x := r.X; x < r.X+r.W; x += dash * 2 {
		c.FillRect(Rect{X: x, Y: r.Y, W: min(dash, r.X+r.W-x), H: width}, col)
		c.FillRect(Rect{X: x, Y: r.Y + r.H - width, W: min(dash, r.X+r.W-x), H: width}, col)
	}
	for y := r.Y; y < r.Y+r.H; y += dash * 2 {
		c.FillRect(Rect{X: r.X, Y: y, W: width, H: min(dash, r.Y+r.H-y)}, col)
		c.FillRect(Rect{X: r.X + r.W - width, Y: y, W: width, H: min(dash, r.Y+r.H-y)}, col)
	}
}

func (c *Canvas) CornerBox(r Rect, arm, width int, col color.RGBA) {
	makeCorner := func(x, y, dx, dy int) {
		c.FillRect(Rect{X: x, Y: y, W: arm, H: width}, col)
		c.FillRect(Rect{X: x, Y: y, W: width, H: arm}, col)
		if dx < 0 {
			c.FillRect(Rect{X: x - arm + width, Y: y, W: arm, H: width}, col)
			c.FillRect(Rect{X: x - width + 1, Y: y, W: width, H: arm}, col)
		}
		if dy < 0 {
			c.FillRect(Rect{X: x, Y: y - arm + width, W: arm, H: width}, col)
			c.FillRect(Rect{X: x, Y: y - width + 1, W: width, H: arm}, col)
		}
	}
	makeCorner(r.X, r.Y, 1, 1)
	makeCorner(r.X+r.W-1, r.Y, -1, 1)
	makeCorner(r.X, r.Y+r.H-1, 1, -1)
	makeCorner(r.X+r.W-1, r.Y+r.H-1, -1, -1)
}

func (c *Canvas) Line(x0, y0, x1, y1, thickness int, col color.RGBA) {
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		c.FillRect(Rect{X: x0 - thickness/2, Y: y0 - thickness/2, W: thickness, H: thickness}, col)
		if x0 == x1 && y0 == y1 {
			break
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

func (c *Canvas) Text(x, y int, text string, scale int, col color.RGBA) int {
	if scale < 1 {
		scale = 1
	}
	cursor := x
	for _, r := range strings.ToUpper(text) {
		glyph, ok := font5x7[r]
		if !ok {
			glyph = font5x7['?']
		}
		for row := 0; row < 7; row++ {
			bits := glyph[row]
			for colIndex := 0; colIndex < 5; colIndex++ {
				if bits&(1<<(4-colIndex)) != 0 {
					c.FillRect(Rect{
						X: cursor + colIndex*scale,
						Y: y + row*scale,
						W: scale,
						H: scale,
					}, col)
				}
			}
		}
		cursor += 6 * scale
	}
	return cursor - x
}

func (c *Canvas) TextWidth(text string, scale int) int {
	if len(text) == 0 {
		return 0
	}
	return len([]rune(text))*6*scale - scale
}

func (c *Canvas) CenterText(centerX, y int, text string, scale int, col color.RGBA) {
	c.Text(centerX-c.TextWidth(text, scale)/2, y, text, scale, col)
}

func (c *Canvas) SavePNG(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, c.Img)
}

func (c *Canvas) BlitScaled(src *Canvas, dst Rect) {
	if src.W == 0 || src.H == 0 || dst.W == 0 || dst.H == 0 {
		return
	}
	for y := 0; y < dst.H; y++ {
		sy := y * src.H / dst.H
		for x := 0; x < dst.W; x++ {
			sx := x * src.W / dst.W
			c.Set(dst.X+x, dst.Y+y, src.Img.RGBAAt(sx, sy))
		}
	}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
