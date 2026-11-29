package main

import "math"

// RGB is a linear-space color with channels in [0,1].
type RGB struct{ R, G, B float64 }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func absd(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

// nearColor reports whether two colors are within a small linear tolerance.
func nearColor(a, b RGB) bool {
	const epsilon = 0.02
	return absd(a.R, b.R) < epsilon && absd(a.G, b.G) < epsilon && absd(a.B, b.B) < epsilon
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

var (
	colorLow   = RGB{0.26, 0.36, 0.20}
	colorMid   = RGB{0.42, 0.38, 0.24}
	colorHigh  = RGB{0.58, 0.56, 0.52}
	colorRock  = RGB{0.36, 0.34, 0.32}
	colorSnow  = RGB{0.92, 0.94, 0.97}
	colorSkirt = RGB{0.16, 0.18, 0.24}
)

// TerrainColor depends only on world position and height, never on the mesh
// level or frame index. Moving the clipmap center therefore cannot make the
// surface appearance slide relative to the ground.
func TerrainColor(t *Terrain, x, z float64) RGB {
	h := t.Height(x, z)

	var c RGB
	switch {
	case h < 4:
		c = colorLow.mix(colorMid, clamp01((h-1)/3))
	case h < 10:
		c = colorMid.mix(colorHigh, clamp01((h-4)/6))
	case h < 16:
		c = colorHigh.mix(colorRock, clamp01((h-10)/6))
	default:
		c = colorRock.mix(colorSnow, clamp01((h-16)/7))
	}

	// Subtle world-anchored checker so any texture drift would be visible.
	cell := 2.0
	ix := math.Floor(x / cell)
	iz := math.Floor(z / cell)
	if int(math.Abs(ix)+math.Abs(iz))%2 == 0 {
		c = c.scale(0.94)
	}
	// Fine deterministic variation, again anchored in world space.
	n := 0.92 + 0.08*valueNoise(x*0.4, z*0.4)
	return c.scale(n)
}
