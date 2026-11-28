package ldi

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3 {
	return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z}
}

func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func (a Vec3) Length() float64 {
	return math.Sqrt(a.Dot(a))
}

func (a Vec3) Normalize() Vec3 {
	n := a.Length()
	if n < 1e-12 {
		return Vec3{}
	}
	return a.Scale(1 / n)
}

// Camera uses a right-handed camera frame with X right, Y down and Z forward,
// matching image coordinates. Yaw rotates around world Y and pitch around world
// X. Positive pitch tilts the view downward.
type Camera struct {
	Width, Height    int
	Focal            float64
	CenterX, CenterY float64
	Position         Vec3
	Yaw, Pitch       float64
	Near             float64
}

func NewCamera(width, height int, focal float64) Camera {
	return Camera{
		Width:   width,
		Height:  height,
		Focal:   focal,
		CenterX: float64(width) * 0.5,
		CenterY: float64(height) * 0.5,
		Near:    1,
	}
}

func (c Camera) basis() (right, down, forward Vec3) {
	cy, sy := math.Cos(c.Yaw), math.Sin(c.Yaw)
	cp, sp := math.Cos(c.Pitch), math.Sin(c.Pitch)

	forward = Vec3{sy * cp, sp, cy * cp}
	right = Vec3{cy, 0, -sy}
	down = Vec3{
		-sp * sy,
		cp,
		-sp * cy,
	}
	return right, down, forward
}

func (c Camera) WorldToCamera(p Vec3) Vec3 {
	right, down, forward := c.basis()
	d := p.Sub(c.Position)
	return Vec3{
		X: d.Dot(right),
		Y: d.Dot(down),
		Z: d.Dot(forward),
	}
}

func (c Camera) CameraToWorld(p Vec3) Vec3 {
	right, down, forward := c.basis()
	return c.Position.
		Add(right.Scale(p.X)).
		Add(down.Scale(p.Y)).
		Add(forward.Scale(p.Z))
}

// Project returns pixel coordinates and camera-space Z. Points at or behind
// the near plane are rejected.
func (c Camera) Project(p Vec3) (x, y, depth float64, ok bool) {
	pc := c.WorldToCamera(p)
	if pc.Z <= c.Near {
		return 0, 0, pc.Z, false
	}
	x = c.Focal*pc.X/pc.Z + c.CenterX
	y = c.Focal*pc.Y/pc.Z + c.CenterY
	return x, y, pc.Z, true
}

// Ray returns a normalized world-space ray through a pixel center.
func (c Camera) Ray(px, py float64) (origin, direction Vec3) {
	right, down, forward := c.basis()
	d := right.Scale((px - c.CenterX) / c.Focal).
		Add(down.Scale((py - c.CenterY) / c.Focal)).
		Add(forward)
	return c.Position, d.Normalize()
}

// Unproject reconstructs the world point at a given camera-space Z.
func (c Camera) Unproject(px, py, depth float64) Vec3 {
	_, direction := c.Ray(px, py)
	_, _, forward := c.basis()
	denom := direction.Dot(forward)
	if denom <= 1e-12 {
		return Vec3{}
	}
	t := depth / denom
	return c.Position.Add(direction.Scale(t))
}
