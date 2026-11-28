package main

import (
	"fmt"
	"math"
)

// RGB is a linear-ish working color in the 0..1 range.
type RGB struct {
	R float64
	G float64
	B float64
}

func rgb(r, g, b float64) RGB {
	return RGB{R: r, G: g, B: b}
}

func hexColor(s string) RGB {
	var v uint32
	fmt.Sscanf(s, "#%06x", &v)
	return RGB{
		R: float64((v>>16)&0xff) / 255,
		G: float64((v>>8)&0xff) / 255,
		B: float64(v&0xff) / 255,
	}
}

func (c RGB) Clamp() RGB {
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	return RGB{clamp(c.R), clamp(c.G), clamp(c.B)}
}

func (c RGB) Add(o RGB) RGB {
	return RGB{c.R + o.R, c.G + o.G, c.B + o.B}
}

func (c RGB) Scale(v float64) RGB {
	return RGB{c.R * v, c.G * v, c.B * v}
}

func (c RGB) Mul(o RGB) RGB {
	return RGB{c.R * o.R, c.G * o.G, c.B * o.B}
}

func (c RGB) Mix(o RGB, t float64) RGB {
	return RGB{
		c.R + (o.R-c.R)*t,
		c.G + (o.G-c.G)*t,
		c.B + (o.B-c.B)*t,
	}
}

func (c RGB) Luma() float64 {
	return c.R*0.2126 + c.G*0.7152 + c.B*0.0722
}

func (c RGB) Hex() string {
	c = c.Clamp()
	return fmt.Sprintf("#%02X%02X%02X",
		int(math.Round(c.R*255)),
		int(math.Round(c.G*255)),
		int(math.Round(c.B*255)))
}

// RGBA is the canvas byte color.
type RGBA struct {
	R, G, B, A uint8
}

func rgba(r, g, b, a uint8) RGBA {
	return RGBA{R: r, G: g, B: b, A: a}
}

func hexRGBA(s string) RGBA {
	var v uint32
	fmt.Sscanf(s, "#%06x", &v)
	return RGBA{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
		A: 255,
	}
}

func (c RGBA) WithAlpha(a uint8) RGBA {
	c.A = a
	return c
}

func (c RGBA) Blend(o RGBA, t float64) RGBA {
	if t <= 0 {
		return c
	}
	if t >= 1 {
		return o
	}
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
	}
	return RGBA{mix(c.R, o.R), mix(c.G, o.G), mix(c.B, o.B), mix(c.A, o.A)}
}

func (c RGBA) Scale(t float64) RGBA {
	t = math.Max(0, math.Min(1, t))
	return RGBA{
		R: uint8(math.Round(float64(c.R) * t)),
		G: uint8(math.Round(float64(c.G) * t)),
		B: uint8(math.Round(float64(c.B) * t)),
		A: c.A,
	}
}

func (c RGBA) RGBA() (uint32, uint32, uint32, uint32) {
	return uint32(c.R) * 257, uint32(c.G) * 257, uint32(c.B) * 257, uint32(c.A) * 257
}

func toRGBA(c RGB) RGBA {
	c = c.Clamp()
	return RGBA{
		R: uint8(math.Round(c.R * 255)),
		G: uint8(math.Round(c.G * 255)),
		B: uint8(math.Round(c.B * 255)),
		A: 255,
	}
}
