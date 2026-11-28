package main

import (
	"image/color"
	"math"
)

const (
	ClipWidth  = 480
	ClipHeight = 360
	ClipFPS    = 24
	ClipFrames = 240
)

type Frame struct {
	W, H int
	Pix  []color.RGBA
}

func newFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, Pix: make([]color.RGBA, w*h)}
}

func (f *Frame) Set(x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	f.Pix[y*f.W+x] = c
}

func (f *Frame) Blend(x, y int, over color.RGBA) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	a := float64(over.A) / 255
	i := y*f.W + x
	base := f.Pix[i]
	f.Pix[i] = color.RGBA{
		R: uint8(float64(over.R)*a + float64(base.R)*(1-a)),
		G: uint8(float64(over.G)*a + float64(base.G)*(1-a)),
		B: uint8(float64(over.B)*a + float64(base.B)*(1-a)),
		A: 255,
	}
}

func (f *Frame) DrawText(x, y int, s string, scale int, col color.RGBA) {
	cursor := x
	for _, r := range s {
		for gy := 0; gy < 7; gy++ {
			for gx := 0; gx < 5; gx++ {
				if !glyphPixel(r, gx, gy) {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						f.Blend(cursor+gx*scale+sx, y+gy*scale+sy, col)
					}
				}
			}
		}
		cursor += 6 * scale
	}
}

func (f *Frame) DrawTextShadow(x, y int, s string, scale int, col color.RGBA) {
	f.DrawText(x+scale, y+scale, s, scale, color.RGBA{0, 0, 0, 190})
	f.DrawText(x, y, s, scale, col)
}

func (f *Frame) Sample(u, v float64) color.RGBA {
	u = math.Max(0, math.Min(1, u))
	v = math.Max(0, math.Min(1, v))
	x := u * float64(f.W-1)
	y := v * float64(f.H-1)
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	x1, y1 := min(x0+1, f.W-1), min(y0+1, f.H-1)
	fx, fy := x-float64(x0), y-float64(y0)
	c00 := f.Pix[y0*f.W+x0]
	c10 := f.Pix[y0*f.W+x1]
	c01 := f.Pix[y1*f.W+x0]
	c11 := f.Pix[y1*f.W+x1]
	return color.RGBA{
		R: uint8(lerp(lerp(float64(c00.R), float64(c10.R), fx), lerp(float64(c01.R), float64(c11.R), fx), fy)),
		G: uint8(lerp(lerp(float64(c00.G), float64(c10.G), fx), lerp(float64(c01.G), float64(c11.G), fx), fy)),
		B: uint8(lerp(lerp(float64(c00.B), float64(c10.B), fx), lerp(float64(c01.B), float64(c11.B), fx), fy)),
		A: 255,
	}
}

type Clip struct {
	W, H, FPS, FrameCount int
	cache                 map[int]*Frame
}

func NewSyntheticClip() *Clip {
	return &Clip{
		W: ClipWidth, H: ClipHeight, FPS: ClipFPS, FrameCount: ClipFrames,
		cache: make(map[int]*Frame),
	}
}

func (c *Clip) clampFrame(index int) int {
	return max(0, min(c.FrameCount-1, index))
}

func (c *Clip) Frame(index int) *Frame {
	index = c.clampFrame(index)
	if f, ok := c.cache[index]; ok {
		return f
	}
	f := renderSyntheticFrame(c.W, c.H, index, c.FPS)
	c.cache[index] = f
	return f
}

// FrameAt uses floor semantics: a timestamp never rounds forward into the
// next frame. That guarantees the paused frame cannot be replaced early.
func (c *Clip) FrameAt(seconds float64) int {
	if seconds <= 0 {
		return 0
	}
	index := int(math.Floor(seconds*float64(c.FPS) + 1e-9))
	return c.clampFrame(index)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func mixColor(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	return color.RGBA{
		R: uint8(lerp(float64(a.R), float64(b.R), t)),
		G: uint8(lerp(float64(a.G), float64(b.G), t)),
		B: uint8(lerp(float64(a.B), float64(b.B), t)),
		A: 255,
	}
}

func hsv(h, s, v float64) color.RGBA {
	h = math.Mod(h, 1)
	if h < 0 {
		h++
	}
	h *= 6
	i := int(math.Floor(h))
	f := h - float64(i)
	p := v * (1 - s)
	q := v * (1 - s*f)
	t := v * (1 - s*(1-f))
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.RGBA{
		R: uint8(math.Round(r * 255)),
		G: uint8(math.Round(g * 255)),
		B: uint8(math.Round(b * 255)),
		A: 255,
	}
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-edge0)/(edge1-edge0)))
	return t * t * (3 - 2*t)
}
