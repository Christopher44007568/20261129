package main

import "math"

type Vec3 [3]float64

func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v[0] + o[0], v[1] + o[1], v[2] + o[2]} }
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v[0] - o[0], v[1] - o[1], v[2] - o[2]} }
func (v Vec3) Scale(s float64) Vec3 {
	return Vec3{v[0] * s, v[1] * s, v[2] * s}
}
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		v[1]*o[2] - v[2]*o[1],
		v[2]*o[0] - v[0]*o[2],
		v[0]*o[1] - v[1]*o[0],
	}
}
func (v Vec3) Dot(o Vec3) float64 { return v[0]*o[0] + v[1]*o[1] + v[2]*o[2] }
func (v Vec3) Len() float64       { return math.Sqrt(v.Dot(v)) }
func (v Vec3) Norm() Vec3 {
	l := v.Len()
	if l < 1e-12 {
		return Vec3{}
	}
	return v.Scale(1 / l)
}

// Mat4 is a column-vector 4x4 matrix stored row-major.
type Mat4 [16]float64

func Identity() Mat4 {
	return Mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
}

func Translate(x, y, z float64) Mat4 {
	m := Identity()
	m[3], m[7], m[11] = x, y, z
	return m
}

func (a Mat4) Mul(b Mat4) Mat4 {
	var r Mat4
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			s := 0.0
			for k := 0; k < 4; k++ {
				s += a[i*4+k] * b[k*4+j]
			}
			r[i*4+j] = s
		}
	}
	return r
}

func (a Mat4) Add(b Mat4) Mat4 {
	var r Mat4
	for i := range r {
		r[i] = a[i] + b[i]
	}
	return r
}

func (a Mat4) Scale(s float64) Mat4 {
	var r Mat4
	for i := range r {
		r[i] = a[i] * s
	}
	return r
}

func (m Mat4) Apply(v Vec3) Vec3 {
	x := m[0]*v[0] + m[1]*v[1] + m[2]*v[2] + m[3]
	y := m[4]*v[0] + m[5]*v[1] + m[6]*v[2] + m[7]
	z := m[8]*v[0] + m[9]*v[1] + m[10]*v[2] + m[11]
	w := m[12]*v[0] + m[13]*v[1] + m[14]*v[2] + m[15]
	if math.Abs(w) > 1e-12 && w != 1 {
		return Vec3{x / w, y / w, z / w}
	}
	return Vec3{x, y, z}
}

// ApplyAffine applies the matrix without any homogeneous divide. Skinning
// blends matrices linearly, so a weight sum != 1 must remain visible as a
// scaled/sheared result instead of being normalized away.
func (m Mat4) ApplyAffine(v Vec3) Vec3 {
	return Vec3{
		m[0]*v[0] + m[1]*v[1] + m[2]*v[2] + m[3],
		m[4]*v[0] + m[5]*v[1] + m[6]*v[2] + m[7],
		m[8]*v[0] + m[9]*v[1] + m[10]*v[2] + m[11],
	}
}

// RotateAxis returns a rotation matrix of angle radians around a unit axis.
func RotateAxis(axis Vec3, angle float64) Mat4 {
	a := axis.Norm()
	x, y, z := a[0], a[1], a[2]
	c, s := math.Cos(angle), math.Sin(angle)
	t := 1 - c
	return Mat4{
		t*x*x + c, t*x*y - s*z, t*x*z + s*y, 0,
		t*x*y + s*z, t*y*y + c, t*y*z - s*x, 0,
		t*x*z - s*y, t*y*z + s*x, t*z*z + c, 0,
		0, 0, 0, 1,
	}
}

// InvertRigid inverts a rigid transform (rotation + translation).
func InvertRigid(m Mat4) Mat4 {
	var r Mat4
	// Transpose the 3x3 rotation part.
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			r[i*4+j] = m[j*4+i]
		}
	}
	t := Vec3{m[3], m[7], m[11]}
	rt := Vec3{
		-(r[0]*t[0] + r[1]*t[1] + r[2]*t[2]),
		-(r[4]*t[0] + r[5]*t[1] + r[6]*t[2]),
		-(r[8]*t[0] + r[9]*t[1] + r[10]*t[2]),
	}
	r[3], r[7], r[11] = rt[0], rt[1], rt[2]
	r[15] = 1
	return r
}
