package main

import (
	"image/color"
	"math"
)

type RGB struct {
	R, G, B float64
}

func (c RGB) Add(o RGB) RGB {
	return RGB{c.R + o.R, c.G + o.G, c.B + o.B}
}

func (c RGB) Mul(s float64) RGB {
	return RGB{c.R * s, c.G * s, c.B * s}
}

func (c RGB) MulRGB(o RGB) RGB {
	return RGB{c.R * o.R, c.G * o.G, c.B * o.B}
}

func mixRGB(a, b RGB, t float64) RGB {
	t = clamp(t, 0, 1)
	return RGB{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

func toneMap(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return 1 - math.Exp(-v)
}

func toSRGB(v float64) uint8 {
	v = clamp(v, 0, 1)
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(clamp(v*255+0.5, 0, 255))
}

func colorFromLinear(c RGB) color.RGBA {
	return color.RGBA{
		R: toSRGB(c.R),
		G: toSRGB(c.G),
		B: toSRGB(c.B),
		A: 255,
	}
}

func hash01(a, b int) float64 {
	n := uint32(a)*0x9e3779b1 ^ uint32(b)*0x85ebca77
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	n *= 0x846ca68b
	n ^= n >> 16
	return float64(n) / 4294967295.0
}
