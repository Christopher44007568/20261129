package main

import (
	"image/color"
	"math"
)

type V3 struct {
	X float64
	Y float64
	Z float64
}

func vec(x, y, z float64) V3 { return V3{X: x, Y: y, Z: z} }

func (a V3) Add(b V3) V3 { return V3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V3) Sub(b V3) V3 { return V3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V3) Mul(s float64) V3 {
	return V3{a.X * s, a.Y * s, a.Z * s}
}
func (a V3) MulV(b V3) V3 {
	return V3{a.X * b.X, a.Y * b.Y, a.Z * b.Z}
}
func (a V3) Lerp(b V3, t float64) V3 {
	return a.Add(b.Sub(a).Mul(clamp01(t)))
}
func (a V3) Luma() float64 { return 0.2126*a.X + 0.7152*a.Y + 0.0722*a.Z }
func (a V3) Max() float64  { return math.Max(a.X, math.Max(a.Y, a.Z)) }
func (a V3) Clamp01() V3 {
	return V3{clamp01(a.X), clamp01(a.Y), clamp01(a.Z)}
}

func (a V3) channel(i int) float64 {
	if i == 0 {
		return a.X
	}
	if i == 1 {
		return a.Y
	}
	return a.Z
}

func (a V3) withChannel(i int, value float64) V3 {
	b := a
	if i == 0 {
		b.X = value
	} else if i == 1 {
		b.Y = value
	} else {
		b.Z = value
	}
	return b
}

func hex(srgb uint32) V3 {
	return vec(
		srgbToLinear(float64((srgb>>16)&0xff)/255),
		srgbToLinear(float64((srgb>>8)&0xff)/255),
		srgbToLinear(float64(srgb&0xff)/255),
	)
}

func srgbToLinear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(v float64) float64 {
	v = clamp01(v)
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func (a V3) ToRGBA() color.RGBA {
	return color.RGBA{
		R: uint8(clamp01(linearToSRGB(a.X))*255 + 0.5),
		G: uint8(clamp01(linearToSRGB(a.Y))*255 + 0.5),
		B: uint8(clamp01(linearToSRGB(a.Z))*255 + 0.5),
		A: 255,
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

func clampRange(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		return 0
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func aces(c V3, exposure float64) V3 {
	x := c.Mul(exposure)
	a, b, d, e := 2.51, 0.03, 2.43, 0.59
	return vec(
		clamp01((x.X*(a*x.X+b))/(x.X*(d*x.X+e)+0.14)),
		clamp01((x.Y*(a*x.Y+b))/(x.Y*(d*x.Y+e)+0.14)),
		clamp01((x.Z*(a*x.Z+b))/(x.Z*(d*x.Z+e)+0.14)),
	)
}
