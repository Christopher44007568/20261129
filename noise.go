package main

import "math"

// Deterministic hash-based noise. No global PRNG state, so results depend
// only on integer lattice coordinates and the seed: re-running the same
// camera path reproduces identical textures.

func hash3(ix, iy, iz int, seed uint64) uint64 {
	h := seed
	h ^= uint64(int64(ix)) * 0x9E3779B97F4A7C15
	h ^= uint64(int64(iy)) * 0xC2B2AE3D27D4EB4F
	h ^= uint64(int64(iz)) * 0x165667B19E3779F9
	h ^= h >> 30
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 27
	h *= 0x94D049BB133111EB
	h ^= h >> 31
	return h
}

func hashToUnit(h uint64) float64 {
	return float64(h>>11) * (1.0 / (1 << 53))
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// valueNoise3 returns a smooth noise value in [0,1] for a 3D point.
// Used in world space so pigment texture sticks to scene surfaces.
func valueNoise3(p Vec3, seed uint64) float64 {
	x0 := int(math.Floor(p.X))
	y0 := int(math.Floor(p.Y))
	z0 := int(math.Floor(p.Z))
	fx := smooth(p.X - float64(x0))
	fy := smooth(p.Y - float64(y0))
	fz := smooth(p.Z - float64(z0))
	c000 := hashToUnit(hash3(x0, y0, z0, seed))
	c100 := hashToUnit(hash3(x0+1, y0, z0, seed))
	c010 := hashToUnit(hash3(x0, y0+1, z0, seed))
	c110 := hashToUnit(hash3(x0+1, y0+1, z0, seed))
	c001 := hashToUnit(hash3(x0, y0, z0+1, seed))
	c101 := hashToUnit(hash3(x0+1, y0, z0+1, seed))
	c011 := hashToUnit(hash3(x0, y0+1, z0+1, seed))
	c111 := hashToUnit(hash3(x0+1, y0+1, z0+1, seed))
	x00 := lerp(c000, c100, fx)
	x10 := lerp(c010, c110, fx)
	x01 := lerp(c001, c101, fx)
	x11 := lerp(c011, c111, fx)
	y0v := lerp(x00, x10, fy)
	y1v := lerp(x01, x11, fy)
	return lerp(y0v, y1v, fz)
}

func fbm3(p Vec3, octaves int, seed uint64) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise3(p, seed+uint64(i)*101)
		norm += amp
		amp *= 0.5
		p = p.Mul(2.03)
	}
	return sum / norm
}

// valueNoise2 is screen-space noise for the fixed paper grain field.
func valueNoise2(x, y float64, seed uint64) float64 {
	ix := int(math.Floor(x))
	iy := int(math.Floor(y))
	fx := smooth(x - float64(ix))
	fy := smooth(y - float64(iy))
	c00 := hashToUnit(hash3(ix, iy, 0, seed))
	c10 := hashToUnit(hash3(ix+1, iy, 0, seed))
	c01 := hashToUnit(hash3(ix, iy+1, 0, seed))
	c11 := hashToUnit(hash3(ix+1, iy+1, 0, seed))
	return lerp(lerp(c00, c10, fx), lerp(c01, c11, fx), fy)
}

func fbm2(x, y float64, octaves int, seed uint64) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise2(x, y, seed+uint64(i)*733)
		norm += amp
		amp *= 0.5
		x *= 2.11
		y *= 2.11
	}
	return sum / norm
}
