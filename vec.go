package main

import "math"

type Vec3 struct{ X, Y, Z float64 }

func V(x, y, z float64) Vec3      { return Vec3{x, y, z} }
func (a Vec3) Add(b Vec3) Vec3    { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3    { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return a.Mul(1 / l)
}

type Color struct{ R, G, B float64 }

func C(r, g, b float64) Color       { return Color{r, g, b} }
func (a Color) Add(b Color) Color   { return Color{a.R + b.R, a.G + b.G, a.B + b.B} }
func (a Color) Mul(s float64) Color { return Color{a.R * s, a.G * s, a.B * s} }
func (a Color) MulC(b Color) Color  { return Color{a.R * b.R, a.G * b.G, a.B * b.B} }
func (a Color) Lerp(b Color, t float64) Color {
	return Color{a.R + (b.R-a.R)*t, a.G + (b.G-a.G)*t, a.B + (b.B-a.B)*t}
}
func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
func (a Color) Clamp() Color { return Color{clamp01(a.R), clamp01(a.G), clamp01(a.B)} }
