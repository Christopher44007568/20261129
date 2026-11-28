// Package noise provides deterministic 3D value noise. The hash has no global
// random state, so identical object-space points always produce identical
// yarn even when the camera rotates.
package noise

import "math"

func hash3(ix, iy, iz int) float64 {
	h := uint32(ix)*374761393 + uint32(iy)*668265263 + uint32(iz)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)
}

func smooth(t float64) float64 {
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// Value3 returns smooth trilinearly interpolated noise in approximately [0,1].
func Value3(x, y, z float64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)
	z0 := math.Floor(z)
	xi, yi, zi := int(x0), int(y0), int(z0)
	fx := smooth(x - x0)
	fy := smooth(y - y0)
	fz := smooth(z - z0)

	c000 := hash3(xi, yi, zi)
	c100 := hash3(xi+1, yi, zi)
	c010 := hash3(xi, yi+1, zi)
	c110 := hash3(xi+1, yi+1, zi)
	c001 := hash3(xi, yi, zi+1)
	c101 := hash3(xi+1, yi, zi+1)
	c011 := hash3(xi, yi+1, zi+1)
	c111 := hash3(xi+1, yi+1, zi+1)

	x00 := lerp(c000, c100, fx)
	x10 := lerp(c010, c110, fx)
	x01 := lerp(c001, c101, fx)
	x11 := lerp(c011, c111, fx)
	y0v := lerp(x00, x10, fy)
	y1v := lerp(x01, x11, fy)
	return lerp(y0v, y1v, fz)
}

// FBM sums octaves of value noise and normalizes the result back to [0,1].
func FBM(x, y, z float64, octaves int, lacunarity, gain float64) float64 {
	sum := 0.0
	amp := 1.0
	freq := 1.0
	norm := 0.0
	for i := 0; i < octaves; i++ {
		sum += Value3(x*freq, y*freq, z*freq) * amp
		norm += amp
		amp *= gain
		freq *= lacunarity
	}
	return sum / norm
}

// Value1 is 3D noise restricted to a line, used for continuous slub/color
// variation along one yarn direction.
func Value1(x float64) float64 { return Value3(x*0.37, 17.31, -9.17) }
