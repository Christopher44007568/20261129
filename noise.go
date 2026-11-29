package main

import "math"

func hash2(ix, iy int, seed uint64) uint64 {
	h := uint64(uint32(ix))*0x9e3779b185ebca87 ^
		uint64(uint32(iy))*0xc2b2ae3d27d4eb4f ^ seed
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}

func hash01(ix, iy int, seed uint64) float64 {
	return float64(hash2(ix, iy, seed)>>11) / float64(uint64(1)<<53)
}

func valueNoise(x, y float64, seed uint64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	tx, ty := x-x0, y-y0
	tx = tx * tx * (3 - 2*tx)
	ty = ty * ty * (3 - 2*ty)
	ix, iy := int(x0), int(y0)
	a := hash01(ix, iy, seed)
	b := hash01(ix+1, iy, seed)
	c := hash01(ix, iy+1, seed)
	d := hash01(ix+1, iy+1, seed)
	return mix(mix(a, b, tx), mix(c, d, tx), ty)
}

func fbm(x, y float64, octaves int, seed uint64) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise(x, y, seed+uint64(i)*0x517cc1b727220a95)
		norm += amp
		x = x*2.03 + 13.7
		y = y*2.01 - 8.3
		amp *= 0.5
	}
	return sum / norm
}

func ridgedNoise(x, y float64, octaves int, seed uint64) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		n := 1 - math.Abs(valueNoise(x, y, seed+uint64(i)*97)-0.5)*2
		sum += amp * n * n
		norm += amp
		x = x*2.07 + 4.1
		y = y*1.97 - 9.2
		amp *= 0.5
	}
	return sum / norm
}

func rngUnit(seed uint64) float64 {
	return float64(hash2(int(seed), int(seed>>32), 0x6a09e667f3bcc909)>>11) /
		float64(uint64(1)<<53)
}
