package main

import "math"

// Vec3 is a 3D vector / RGB color.
type Vec3 struct{ X, Y, Z float64 }

func V(x, y, z float64) Vec3 { return Vec3{x, y, z} }

func (a Vec3) Add(b Vec3) Vec3      { return V(a.X+b.X, a.Y+b.Y, a.Z+b.Z) }
func (a Vec3) Sub(b Vec3) Vec3      { return V(a.X-b.X, a.Y-b.Y, a.Z-b.Z) }
func (a Vec3) Scale(s float64) Vec3 { return V(a.X*s, a.Y*s, a.Z*s) }
func (a Vec3) Mul(b Vec3) Vec3      { return V(a.X*b.X, a.Y*b.Y, a.Z*b.Z) }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return V(a.Y*b.Z-a.Z*b.Y, a.Z*b.X-a.X*b.Z, a.X*b.Y-a.Y*b.X)
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Neg() Vec3    { return V(-a.X, -a.Y, -a.Z) }
func (a Vec3) Norm() Vec3   { return a.Scale(1 / a.Len()) }
func (a Vec3) Lerp(b Vec3, t float64) Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}

// Reflect mirrors direction d about unit normal n.
func Reflect(d, n Vec3) Vec3 { return d.Sub(n.Scale(2 * d.Dot(n))) }

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func saturate(x float64) float64 { return clamp(x, 0, 1) }

// smoothstep from e0 (0) to e1 (1).
func smoothstep(e0, e1, x float64) float64 {
	t := saturate((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

// Ray is a half-line.
type Ray struct{ Orig, Dir Vec3 }

func (r Ray) At(t float64) Vec3 { return r.Orig.Add(r.Dir.Scale(t)) }

// toRGB converts a linear color to 8-bit sRGB-ish (gamma 2.2).
func toRGB(c Vec3) (r, g, b uint8) {
	enc := func(x float64) uint8 {
		x = saturate(x)
		x = math.Pow(x, 1.0/2.2)
		return uint8(x*255 + 0.5)
	}
	return enc(c.X), enc(c.Y), enc(c.Z)
}

func rgb(r, g, b float64) Vec3 { return V(r, g, b) }
