package main

import "math"

type Vec2 struct {
	X, Y float64
}

type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3 {
	return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z}
}

func (a Vec3) Mul(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func (a Vec3) Len() float64 {
	return math.Sqrt(a.Dot(a))
}

func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return a.Mul(1 / l)
}

func (a Vec3) Lerp(b Vec3, t float64) Vec3 {
	return a.Add(b.Sub(a).Mul(t))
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

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(lo, hi, v float64) float64 {
	t := clamp((v-lo)/(hi-lo), 0, 1)
	return t * t * (3 - 2*t)
}

func mixColor(a, b RGB, t float64) RGB {
	return RGB{
		R: lerp(a.R, b.R, t),
		G: lerp(a.G, b.G, t),
		B: lerp(a.B, b.B, t),
	}
}

func hash2i(x, y int, seed uint32) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + seed*2654435761
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n&0xffffff) / float64(0xffffff)
}

func valueNoise(x, y float64, seed uint32) float64 {
	xi, yi := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := x-float64(xi), y-float64(yi)
	tx = tx * tx * (3 - 2*tx)
	ty = ty * ty * (3 - 2*ty)
	a := hash2i(xi, yi, seed)
	b := hash2i(xi+1, yi, seed)
	c := hash2i(xi, yi+1, seed)
	d := hash2i(xi+1, yi+1, seed)
	return lerp(lerp(a, b, tx), lerp(c, d, tx), ty)
}

func fbmNoise(x, y float64, seed uint32) float64 {
	n := 0.0
	amp := 0.55
	freq := 1.0
	for i := 0; i < 4; i++ {
		n += amp * valueNoise(x*freq, y*freq, seed+uint32(i)*17)
		freq *= 2.03
		amp *= 0.5
	}
	return n
}
