package main

import "math"

// V3 is a 3D vector / point.
type V3 struct{ X, Y, Z float64 }

func Add(a, b V3) V3           { return V3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func Sub(a, b V3) V3           { return V3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func Scale(a V3, s float64) V3 { return V3{a.X * s, a.Y * s, a.Z * s} }
func Dot(a, b V3) float64      { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func Cross(a, b V3) V3 {
	return V3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func Len(a V3) float64 { return math.Sqrt(Dot(a, a)) }
func Norm(a V3) V3 {
	l := Len(a)
	if l < 1e-12 {
		return V3{}
	}
	return Scale(a, 1/l)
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

func smoothstep(t float64) float64 {
	t = clamp(t, 0, 1)
	return t * t * (3 - 2*t)
}

// Camera is a simple pinhole camera.
type Camera struct {
	Pos, Fwd, Right, Up V3
	F                   float64 // focal length in pixels
	W, H                int
}

func NewCamera(pos, target V3, fovYDeg float64, w, h int) Camera {
	fwd := Norm(Sub(target, pos))
	right := Norm(Cross(fwd, V3{0, 1, 0}))
	up := Cross(right, fwd)
	f := (float64(h) / 2) / math.Tan(fovYDeg*math.Pi/360)
	return Camera{Pos: pos, Fwd: fwd, Right: right, Up: up, F: f, W: w, H: h}
}

// Project maps a world point to screen coordinates; z is view depth.
func (c Camera) Project(p V3) (x, y, z float64, ok bool) {
	d := Sub(p, c.Pos)
	z = Dot(d, c.Fwd)
	if z < 0.1 {
		return 0, 0, z, false
	}
	x = c.F*Dot(d, c.Right)/z + float64(c.W)/2
	y = float64(c.H)/2 - c.F*Dot(d, c.Up)/z
	return x, y, z, true
}

// Depth returns the view-space depth of a point.
func (c Camera) Depth(p V3) float64 { return Dot(Sub(p, c.Pos), c.Fwd) }

// ToView transforms a world point into camera space (z = forward depth).
func (c Camera) ToView(p V3) V3 {
	d := Sub(p, c.Pos)
	return V3{Dot(d, c.Right), Dot(d, c.Up), Dot(d, c.Fwd)}
}

// ProjectView projects a camera-space point to screen coordinates.
func (c Camera) ProjectView(v V3) (x, y float64) {
	x = c.F*v.X/v.Z + float64(c.W)/2
	y = float64(c.H)/2 - c.F*v.Y/v.Z
	return x, y
}
