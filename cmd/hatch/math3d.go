package main

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3      { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		v.Y*o.Z - v.Z*o.Y,
		v.Z*o.X - v.X*o.Z,
		v.X*o.Y - v.Y*o.X,
	}
}
func (v Vec3) Len2() float64 { return v.Dot(v) }
func (v Vec3) Len() float64  { return math.Sqrt(v.Len2()) }

func (v Vec3) Normalize() Vec3 {
	n := v.Len()
	if n < 1e-12 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

func clampf(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func smoothstep(a, b, x float64) float64 {
	t := clampf((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// Camera is an upright pinhole camera: view direction yaw/pitch with no roll,
// so screen up always tracks world up and the horizon stays horizontal.
type Camera struct {
	Origin  Vec3
	Forward Vec3
	Right   Vec3
	Up      Vec3
	Focal   float64
}

func NewCamera(eye, target Vec3, focal float64) Camera {
	f := target.Sub(eye).Normalize()
	worldUp := Vec3{0, 1, 0}
	r := f.Cross(worldUp).Normalize()
	u := r.Cross(f).Normalize()
	return Camera{Origin: eye, Forward: f, Right: r, Up: u, Focal: focal}
}

// RayFor maps a normalized screen coordinate (ndc in [-1,1], y up) to a ray.
func (c Camera) RayFor(ndcX, ndcY float64) Ray {
	dir := c.Forward.Scale(c.Focal).
		Add(c.Right.Scale(ndcX)).
		Add(c.Up.Scale(ndcY)).
		Normalize()
	return Ray{Origin: c.Origin, Dir: dir}
}

type Ray struct {
	Origin Vec3
	Dir    Vec3
}

func (r Ray) At(t float64) Vec3 { return r.Origin.Add(r.Dir.Scale(t)) }
