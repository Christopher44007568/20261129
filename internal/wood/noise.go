package wood

import (
	"math"
)

func hash3(x, y, z int64, seed uint64) float64 {
	h := seed ^ uint64(x)*0x9e3779b185ebca87
	h ^= uint64(y) * 0xc2b2ae3d27d4eb4f
	h ^= uint64(z) * 0x165667b19e3779f9
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return float64(h>>11) / float64(uint64(1)<<53)
}

func valueNoise(x, y, z float64, seed uint64) float64 {
	xi, yi, zi := int64(math.Floor(x)), int64(math.Floor(y)), int64(math.Floor(z))
	xf, yf, zf := x-float64(xi), y-float64(yi), z-float64(zi)
	xf = xf * xf * (3 - 2*xf)
	yf = yf * yf * (3 - 2*yf)
	zf = zf * zf * (3 - 2*zf)

	a := hash3(xi, yi, zi, seed)
	b := hash3(xi+1, yi, zi, seed)
	c := hash3(xi, yi+1, zi, seed)
	d := hash3(xi+1, yi+1, zi, seed)
	e := hash3(xi, yi, zi+1, seed)
	f := hash3(xi+1, yi, zi+1, seed)
	g := hash3(xi, yi+1, zi+1, seed)
	h := hash3(xi+1, yi+1, zi+1, seed)

	ab := a + (b-a)*xf
	cd := c + (d-c)*xf
	ef := e + (f-e)*xf
	gh := g + (h-g)*xf
	return (ab+(cd-ab)*yf)*(1-zf) + (ef+(gh-ef)*yf)*zf
}

func fbm(x, y, z float64, seed uint64, octaves int) float64 {
	var sum, amp, norm float64
	amp = 1
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise(x, y, z, seed+uint64(i)*0x9e3779b9)
		norm += amp
		x, y, z = x*2.03+17.1, y*2.03-9.7, z*2.03+5.3
		amp *= 0.5
	}
	return sum / norm
}
