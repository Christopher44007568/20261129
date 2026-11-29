package main

import "math"

// Terrain is a deterministic, world-anchored height field. Every query at the
// same (x, z) returns exactly the same height, regardless of which clipmap
// level or which camera-center frame asks for it. That single function is the
// guarantee that heights match across levels and that textures never slide.
type Terrain struct {
	base float64
}

func NewTerrain() *Terrain {
	return &Terrain{base: 1.5}
}

// hash2 is a stable integer hash used as a pseudo-random corner value.
func hash2(ix, iy int) float64 {
	n := uint32(ix)*374761393 + uint32(iy)*668265263
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n) / float64(1<<32)
}

func smooth(t float64) float64 {
	return t * t * (3 - 2*t)
}

// valueNoise performs bilinear value noise on an integer lattice of spacing 1.
func valueNoise(x, y float64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)
	ix := int(x0)
	iy := int(y0)
	fx := smooth(x - x0)
	fy := smooth(y - y0)

	v00 := hash2(ix, iy)
	v10 := hash2(ix+1, iy)
	v01 := hash2(ix, iy+1)
	v11 := hash2(ix+1, iy+1)

	a := v00 + (v10-v00)*fx
	b := v01 + (v11-v01)*fx
	return a + (b-a)*fy
}

// fbm stacks octaves of value noise for rolling detail.
func fbm(x, z float64, octaves int) float64 {
	var sum, amp, norm float64
	freq := 1.0
	amp = 1.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise(x*freq, z*freq)
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	return sum / norm
}

// ridged produces sharp mountain crests instead of smooth hills.
func ridged(x, z float64, octaves int) float64 {
	var sum, amp, norm float64
	freq := 0.08
	amp = 1.0
	for i := 0; i < octaves; i++ {
		n := 1.0 - math.Abs(2.0*valueNoise(x*freq+11.7, z*freq-4.2)-1.0)
		sum += amp * n * n
		norm += amp
		amp *= 0.55
		freq *= 2.1
	}
	return sum / norm
}

// Height is the single source of truth for elevation in world space.
func (t *Terrain) Height(x, z float64) float64 {
	rolling := (fbm(x*0.06, z*0.06, 4) - 0.5) * 10.0
	mountains := ridged(x*0.9+30.0, z*0.9-15.0, 4)
	mountains *= math.Pow(ridged(x*0.13-7.0, z*0.13+22.0, 3), 1.5) * 16.0
	detail := (fbm(x*0.25+5.0, z*0.25-9.0, 3) - 0.5) * 1.4
	return t.base + rolling + mountains + detail
}
