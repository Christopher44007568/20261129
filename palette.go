package main

import "math"

// RGB is a straight-alpha color in the 0..1 range.
type RGB struct {
	R float64
	G float64
	B float64
}

func hex(v uint32) RGB {
	return RGB{
		R: float64((v>>16)&0xff) / 255,
		G: float64((v>>8)&0xff) / 255,
		B: float64(v&0xff) / 255,
	}
}

func (c RGB) scale(k float64) RGB {
	return RGB{c.R * k, c.G * k, c.B * k}
}

func (c RGB) mix(o RGB, t float64) RGB {
	return RGB{
		R: c.R + (o.R-c.R)*t,
		G: c.G + (o.G-c.G)*t,
		B: c.B + (o.B-c.B)*t,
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

func smoothstep(e0, e1, x float64) float64 {
	t := clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

// The limited palette keeps every output colour intentional. The ordering is
// also used by the semantic quantizers below.
const (
	paletteInk = iota
	paletteNight
	paletteNavy
	paletteDeepTeal
	paletteTeal
	palettePine
	paletteSage
	paletteMint
	paletteBone
	paletteCream
	paletteAmber
	paletteCoral
	paletteCrimson
	palettePlum
	paletteMauve
	paletteRose
)

var palette = [...]RGB{
	hex(0x080b18), // ink
	hex(0x101b2d), // night
	hex(0x183047), // navy
	hex(0x244c59), // deep teal
	hex(0x356f72), // teal
	hex(0x528f83), // pine
	hex(0x84b49a), // sage
	hex(0xc4d9b6), // mint
	hex(0xe9e3bc), // bone
	hex(0xf7d99a), // cream
	hex(0xf2a65f), // amber
	hex(0xe96d55), // coral
	hex(0xb83f57), // crimson
	hex(0x6d3e5b), // plum
	hex(0xa96172), // mauve
	hex(0xd88983), // rose
}

var characterPalette = []int{
	paletteInk, paletteNight, paletteCrimson, paletteCoral,
	palettePlum, paletteMauve, paletteRose, paletteBone,
	paletteCream, paletteAmber,
}

var platformPalette = []int{
	paletteInk, paletteNight, paletteNavy, paletteDeepTeal,
	paletteTeal, palettePine, paletteMint, paletteBone,
}

func colorDistance(a, b RGB) float64 {
	// A cheap perceptual metric: luminance dominates, chroma still separates
	// the coral scarf from the teal background.
	dr := a.R - b.R
	dg := a.G - b.G
	db := a.B - b.B
	dy := 0.299*dr + 0.587*dg + 0.114*db
	return 0.55*dy*dy + 0.75*(dr*dr+dg*dg+db*db)
}

func nearestColor(c RGB) int {
	return nearestIn(c, nil)
}

func nearestIn(c RGB, allowed []int) int {
	best := 0
	bestDistance := math.Inf(1)
	first := 0
	last := len(palette) - 1
	if len(allowed) > 0 {
		first = 0
		last = len(allowed) - 1
	}
	for i := first; i <= last; i++ {
		index := i
		if len(allowed) > 0 {
			index = allowed[i]
		}
		d := colorDistance(c, palette[index])
		if d < bestDistance {
			bestDistance = d
			best = index
		}
	}
	return best
}
