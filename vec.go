package main

import "math"

// Vec3 is a minimal 3D vector used for direction math.
type Vec3 struct{ X, Y, Z float64 }

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) Len() float64 { return math.Sqrt(v.Dot(v)) }

func (v Vec3) Norm() Vec3 {
	l := v.Len()
	if l == 0 {
		return Vec3{0, 0, 1}
	}
	return v.Scale(1 / l)
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// rotate applies yaw (around Y), then pitch (around X), then roll (around Z).
// Angles are in degrees. Used to rotate the virtual camera when re-rendering
// views from the cubemap.
func rotate(d Vec3, yaw, pitch, roll float64) Vec3 {
	cy, sy := math.Cos(yaw*math.Pi/180), math.Sin(yaw*math.Pi/180)
	cp, sp := math.Cos(pitch*math.Pi/180), math.Sin(pitch*math.Pi/180)
	cr, sr := math.Cos(roll*math.Pi/180), math.Sin(roll*math.Pi/180)
	// yaw
	d = Vec3{cy*d.X + sy*d.Z, d.Y, -sy*d.X + cy*d.Z}
	// pitch
	d = Vec3{d.X, cp*d.Y - sp*d.Z, sp*d.Y + cp*d.Z}
	// roll
	d = Vec3{cr*d.X - sr*d.Y, sr*d.X + cr*d.Y, d.Z}
	return d
}
