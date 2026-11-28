package main

import "math"

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func V(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (a Vec3) Add(b Vec3) Vec3 {
	return V(a.X+b.X, a.Y+b.Y, a.Z+b.Z)
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return V(a.X-b.X, a.Y-b.Y, a.Z-b.Z)
}

func (a Vec3) Mul(s float64) Vec3 {
	return V(a.X*s, a.Y*s, a.Z*s)
}

func (a Vec3) MulV(b Vec3) Vec3 {
	return V(a.X*b.X, a.Y*b.Y, a.Z*b.Z)
}

func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func (a Vec3) Cross(b Vec3) Vec3 {
	return V(
		a.Y*b.Z-a.Z*b.Y,
		a.Z*b.X-a.X*b.Z,
		a.X*b.Y-a.Y*b.X,
	)
}

func (a Vec3) Length() float64 {
	return math.Sqrt(a.Dot(a))
}

func (a Vec3) Normalize() Vec3 {
	n := a.Length()
	if n < 1e-12 {
		return Vec3{}
	}
	return a.Mul(1 / n)
}

func (a Vec3) Lerp(b Vec3, t float64) Vec3 {
	return a.Add(b.Sub(a).Mul(t))
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

func smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

type Color struct {
	R float64
	G float64
	B float64
}

func C(r, g, b float64) Color {
	return Color{R: r, G: g, B: b}
}

func (a Color) Add(b Color) Color {
	return C(a.R+b.R, a.G+b.G, a.B+b.B)
}

func (a Color) Mul(s float64) Color {
	return C(a.R*s, a.G*s, a.B*s)
}

func (a Color) MulColor(b Color) Color {
	return C(a.R*b.R, a.G*b.G, a.B*b.B)
}

func (a Color) Lerp(b Color, t float64) Color {
	t = clamp01(t)
	return C(
		a.R+(b.R-a.R)*t,
		a.G+(b.G-a.G)*t,
		a.B+(b.B-a.B)*t,
	)
}

type Mat3 struct {
	XX, XY, XZ float64
	YX, YY, YZ float64
	ZX, ZY, ZZ float64
}

func (m Mat3) MulV(v Vec3) Vec3 {
	return V(
		m.XX*v.X+m.XY*v.Y+m.XZ*v.Z,
		m.YX*v.X+m.YY*v.Y+m.YZ*v.Z,
		m.ZX*v.X+m.ZY*v.Y+m.ZZ*v.Z,
	)
}

func (m Mat3) TransposeMulV(v Vec3) Vec3 {
	return V(
		m.XX*v.X+m.YX*v.Y+m.ZX*v.Z,
		m.XY*v.X+m.YY*v.Y+m.ZY*v.Z,
		m.XZ*v.X+m.YZ*v.Y+m.ZZ*v.Z,
	)
}

func rotationY(a float64) Mat3 {
	s, c := math.Sin(a), math.Cos(a)
	return Mat3{c, 0, s, 0, 1, 0, -s, 0, c}
}

func rotationZ(a float64) Mat3 {
	s, c := math.Sin(a), math.Cos(a)
	return Mat3{c, -s, 0, s, c, 0, 0, 0, 1}
}
