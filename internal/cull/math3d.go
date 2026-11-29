package cull

import "math"

// Vec3 is a minimal 3D vector used by every geometric test.
type Vec3 struct {
	X, Y, Z float64
}

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3      { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Length() float64 { return math.Sqrt(v.Dot(v)) }

func (v Vec3) Normalized() Vec3 {
	length := v.Length()
	if length < 1e-12 {
		return Vec3{}
	}
	return v.Scale(1 / length)
}

// Mat4 is a column-major 4x4 matrix compatible with the Gribb-Hartmann
// frustum extraction formulas.
type Mat4 [16]float64

func Identity() Mat4 {
	var m Mat4
	m[0], m[5], m[10], m[15] = 1, 1, 1, 1
	return m
}

func Mul(a, b Mat4) Mat4 {
	var out Mat4
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			sum := 0.0
			for k := 0; k < 4; k++ {
				sum += a[k*4+row] * b[col*4+k]
			}
			out[col*4+row] = sum
		}
	}
	return out
}

func (m Mat4) Transform(v Vec3) Vec3 {
	x := m[0]*v.X + m[4]*v.Y + m[8]*v.Z + m[12]
	y := m[1]*v.X + m[5]*v.Y + m[9]*v.Z + m[13]
	z := m[2]*v.X + m[6]*v.Y + m[10]*v.Z + m[14]
	w := m[3]*v.X + m[7]*v.Y + m[11]*v.Z + m[15]
	return Vec3{x / w, y / w, z / w}
}

// Perspective builds an OpenGL-style perspective projection matrix.
func Perspective(fovY, aspect, near, far float64) Mat4 {
	f := 1 / math.Tan(fovY/2)
	var m Mat4
	m[0] = f / aspect
	m[5] = f
	m[10] = (far + near) / (near - far)
	m[11] = -1
	m[14] = (2 * far * near) / (near - far)
	return m
}

// LookAt builds a right-handed view matrix.
func LookAt(eye, center, upHint Vec3) Mat4 {
	f := center.Sub(eye).Normalized()
	s := f.Cross(upHint).Normalized()
	u := s.Cross(f)
	var m Mat4
	m[0], m[4], m[8], m[12] = s.X, s.Y, s.Z, -s.Dot(eye)
	m[1], m[5], m[9], m[13] = u.X, u.Y, u.Z, -u.Dot(eye)
	m[2], m[6], m[10], m[14] = -f.X, -f.Y, -f.Z, f.Dot(eye)
	m[15] = 1
	return m
}

// Plane stores a unit-length outward frustum plane: n dot p + d = 0.
type Plane struct {
	N Vec3
	D float64
}

func (p Plane) Distance(point Vec3) float64 { return p.N.Dot(point) + p.D }

// Frustum is the set of six outward-facing planes.
type Frustum [6]Plane

// FrustumFromMatrix extracts world-space planes from a view-projection matrix.
func FrustumFromMatrix(m Mat4) Frustum {
	raw := [6]Plane{
		{N: Vec3{m[3] + m[0], m[7] + m[4], m[11] + m[8]}, D: m[15] + m[12]},
		{N: Vec3{m[3] - m[0], m[7] - m[4], m[11] - m[8]}, D: m[15] - m[12]},
		{N: Vec3{m[3] + m[1], m[7] + m[5], m[11] + m[9]}, D: m[15] + m[13]},
		{N: Vec3{m[3] - m[1], m[7] - m[5], m[11] - m[9]}, D: m[15] - m[13]},
		{N: Vec3{m[3] + m[2], m[7] + m[6], m[11] + m[10]}, D: m[15] + m[14]},
		{N: Vec3{m[3] - m[2], m[7] - m[6], m[11] - m[10]}, D: m[15] - m[14]},
	}
	for i := range raw {
		length := raw[i].N.Length()
		raw[i].N = raw[i].N.Scale(1 / length)
		raw[i].D /= length
	}
	return Frustum(raw)
}

// BBox is an axis-aligned bounding box in world space.
type BBox struct {
	Min Vec3
	Max Vec3
}

func (b BBox) Center() Vec3 {
	return b.Min.Add(b.Max).Scale(0.5)
}

func (b BBox) Extents() Vec3 {
	return b.Max.Sub(b.Min).Scale(0.5)
}

func (b BBox) Radius() float64 {
	return b.Extents().Length()
}

func (b BBox) Corners() [8]Vec3 {
	return [8]Vec3{
		{b.Min.X, b.Min.Y, b.Min.Z}, {b.Max.X, b.Min.Y, b.Min.Z},
		{b.Max.X, b.Max.Y, b.Min.Z}, {b.Min.X, b.Max.Y, b.Min.Z},
		{b.Min.X, b.Min.Y, b.Max.Z}, {b.Max.X, b.Min.Y, b.Max.Z},
		{b.Max.X, b.Max.Y, b.Max.Z}, {b.Min.X, b.Max.Y, b.Max.Z},
	}
}

// SphereDistance classifies a sphere against one outward plane.
// Negative values mean fully outside, positive values mean fully inside.
func SpherePlaneDistance(center Vec3, radius float64, plane Plane) (min, max float64) {
	d := plane.Distance(center)
	return d - radius, d + radius
}
