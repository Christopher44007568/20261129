package sim

import "math"

// hash3i is a deterministic integer hash giving values in [0, 1).
func hash3i(ix, iy, iz int, seed uint64) float64 {
	h := seed
	h ^= uint64(uint32(ix))*0x9E3779B1 + 0x85EBCA77
	h ^= uint64(uint32(iy))*0xC2B2AE3D + 0x27D4EB2F
	h ^= uint64(uint32(iz))*0x165667B1 + 0x9E3779B9
	h = (h ^ (h >> 31)) * 0x7FB5D305
	h = (h ^ (h >> 27)) * 0xC4CEB9FE
	h ^= h >> 33
	return float64(h&0xFFFFFFFF) / float64(0x100000000)
}

func smooth(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// ValueNoise3D returns trilinearly interpolated value noise in roughly [0, 1].
func ValueNoise3D(x, y, z float64, seed uint64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)
	z0 := math.Floor(z)
	ix, iy, iz := int(x0), int(y0), int(z0)
	fx, fy, fz := smooth(x-x0), smooth(y-y0), smooth(z-z0)

	c000 := hash3i(ix, iy, iz, seed)
	c100 := hash3i(ix+1, iy, iz, seed)
	c010 := hash3i(ix, iy+1, iz, seed)
	c110 := hash3i(ix+1, iy+1, iz, seed)
	c001 := hash3i(ix, iy, iz+1, seed)
	c101 := hash3i(ix+1, iy, iz+1, seed)
	c011 := hash3i(ix, iy+1, iz+1, seed)
	c111 := hash3i(ix+1, iy+1, iz+1, seed)

	x00 := lerp(c000, c100, fx)
	x10 := lerp(c010, c110, fx)
	x01 := lerp(c001, c101, fx)
	x11 := lerp(c011, c111, fx)
	y0v := lerp(x00, x10, fy)
	y1v := lerp(x01, x11, fy)
	return lerp(y0v, y1v, fz)
}

// FBM3D stacks octaves of value noise and returns normalized output in [0, 1].
func FBM3D(x, y, z float64, octaves int, seed uint64) float64 {
	amp, sum, norm := 1.0, 0.0, 0.0
	freq := 1.0
	for i := 0; i < octaves; i++ {
		sum += amp * ValueNoise3D(x*freq, y*freq, z*freq, seed+uint64(i)*1013)
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	return sum / norm
}

// clamp restricts v to [lo, hi].
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float64) float64 { return clamp(v, 0, 1) }
