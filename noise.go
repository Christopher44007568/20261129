package main

import "math"

func hashInt(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0x00ffffff) / float64(0x01000000)
}

func hash1D(x int) float64 {
	return hashInt(x, 0x9e37)
}

func valueNoise2(x, y float64) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	ux := fx * fx * (3 - 2*fx)
	uy := fy * fy * (3 - 2*fy)
	a := hashInt(ix, iy)
	b := hashInt(ix+1, iy)
	c := hashInt(ix, iy+1)
	d := hashInt(ix+1, iy+1)
	return lerp(lerp(a, b, ux), lerp(c, d, ux), uy)
}

func fbm2(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise2(x, y)
		norm += amp
		x = x*2.03 + 17.1
		y = y*2.03 + 9.7
		amp *= 0.5
	}
	return sum / norm
}

func valueNoise1(x float64) float64 {
	i := int(math.Floor(x))
	f := x - float64(i)
	u := f * f * (3 - 2*f)
	return lerp(hash1D(i), hash1D(i+1), u)
}

func fbm1(x float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise1(x)
		norm += amp
		x = x*2.07 + 13.3
		amp *= 0.5
	}
	return sum / norm
}
