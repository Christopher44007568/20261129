package render

import "math"

func smooth01(t float64) float64 {
	t = clampf(t, 0, 1)
	return t * t * (3 - 2*t)
}

// environment returns a smooth vertical studio gradient. The entire lower
// hemisphere (including every floor ray) is the constant horizon color, and
// the upper hemisphere eases away from it with no piecewise discontinuity.
func (sc *Scene) environment(dir Vec3) Vec3 {
	top := Vec3{0.05, 0.055, 0.07}
	horizon := Vec3{0.17, 0.165, 0.175}

	k := 0.0
	if dir.Y > 0 {
		k = smooth01(dir.Y)
	}
	c := horizon.Scale(1 - k).Add(top.Scale(k))

	glowDir := Vec3{-0.25, 0.45, -0.85}.Norm()
	g := math.Pow(clampf(dir.Dot(glowDir), 0, 1), 6)
	// Fade the glow continuously with elevation so its lower edge cannot
	// read as a hard arc across the backdrop.
	vertical := smooth01((dir.Y + 0.1) / 0.7)
	c = c.Add(Vec3{0.35, 0.18, 0.1}.Scale(g * 0.35 * vertical))
	return c
}
