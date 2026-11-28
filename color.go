package main

import "math"

type RGB struct {
	R, G, B float64
}

func (c RGB) Mul(s float64) RGB {
	return RGB{c.R * s, c.G * s, c.B * s}
}

func (c RGB) Add(o RGB) RGB {
	return RGB{c.R + o.R, c.G + o.G, c.B + o.B}
}

func (c RGB) MulRGB(o RGB) RGB {
	return RGB{c.R * o.R, c.G * o.G, c.B * o.B}
}

func (c RGB) Clamp() RGB {
	return RGB{clamp(c.R, 0, 1), clamp(c.G, 0, 1), clamp(c.B, 0, 1)}
}

func (c RGB) LinearToSRGB() RGB {
	f := func(v float64) float64 {
		v = clamp(v, 0, 1)
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return RGB{f(c.R), f(c.G), f(c.B)}
}

var (
	skyTop      = RGB{0.16, 0.30, 0.43}
	skyHorizon  = RGB{0.72, 0.73, 0.61}
	sunColor    = RGB{1.00, 0.82, 0.54}
	ambientSky  = RGB{0.22, 0.31, 0.40}
	ambientSoil = RGB{0.18, 0.16, 0.11}
	fogColor    = RGB{0.66, 0.69, 0.61}
)
