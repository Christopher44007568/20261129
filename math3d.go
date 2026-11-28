package main

import "math"

type Vec2 struct {
	X, Y float64
}

func (a Vec2) Add(b Vec2) Vec2 { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2 { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(s float64) Vec2 {
	return Vec2{a.X * s, a.Y * s}
}

type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

func dot3(a, b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func cross3(a, b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func length3(v Vec3) float64 {
	return math.Sqrt(dot3(v, v))
}

func normalize3(v Vec3) Vec3 {
	n := length3(v)
	if n == 0 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

type Mat3 [3][3]float64

func identity3() Mat3 {
	return Mat3{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
}

func mul3(a, b Mat3) Mat3 {
	var out Mat3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			out[r][c] = a[r][0]*b[0][c] + a[r][1]*b[1][c] + a[r][2]*b[2][c]
		}
	}
	return out
}

func apply3(m Mat3, v Vec3) Vec3 {
	return Vec3{
		X: m[0][0]*v.X + m[0][1]*v.Y + m[0][2]*v.Z,
		Y: m[1][0]*v.X + m[1][1]*v.Y + m[1][2]*v.Z,
		Z: m[2][0]*v.X + m[2][1]*v.Y + m[2][2]*v.Z,
	}
}

func rotationYXZ(yaw, pitch, roll float64) Mat3 {
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	cp, sp := math.Cos(pitch), math.Sin(pitch)
	cr, sr := math.Cos(roll), math.Sin(roll)
	ry := Mat3{{cy, 0, sy}, {0, 1, 0}, {-sy, 0, cy}}
	rx := Mat3{{1, 0, 0}, {0, cp, -sp}, {0, sp, cp}}
	rz := Mat3{{cr, -sr, 0}, {sr, cr, 0}, {0, 0, 1}}
	return mul3(ry, mul3(rx, rz))
}

type Camera struct {
	Eye    Vec3
	Target Vec3
	Up     Vec3
	FOVY   float64
}

type Projector struct {
	eye     Vec3
	forward Vec3
	right   Vec3
	up      Vec3
	focal   float64
	cx      float64
	cy      float64
}

func NewProjector(camera Camera, width, height int) Projector {
	forward := normalize3(camera.Target.Sub(camera.Eye))
	right := normalize3(cross3(forward, camera.Up))
	up := normalize3(cross3(right, forward))
	focal := (0.5 * float64(height)) / math.Tan(camera.FOVY*0.5)
	return Projector{
		eye:     camera.Eye,
		forward: forward,
		right:   right,
		up:      up,
		focal:   focal,
		cx:      0.5 * float64(width),
		cy:      0.5 * float64(height),
	}
}

// Project returns screen coordinates and camera-space depth. Points at or
// behind the near plane are rejected.
func (p Projector) Project(world Vec3) (Vec2, float64, bool) {
	rel := world.Sub(p.eye)
	depth := dot3(rel, p.forward)
	if depth <= 1e-6 {
		return Vec2{}, depth, false
	}
	x := dot3(rel, p.right)
	y := dot3(rel, p.up)
	return Vec2{
		X: p.cx + p.focal*x/depth,
		Y: p.cy - p.focal*y/depth,
	}, depth, true
}

type Screen struct {
	Center Vec3
	Right  Vec3
	Up     Vec3
	HalfW  float64
	HalfH  float64
}

func (s Screen) Corner(u, v float64) Vec3 {
	x := (u*2 - 1) * s.HalfW
	y := (1 - v*2) * s.HalfH
	return s.Center.Add(s.Right.Scale(x)).Add(s.Up.Scale(y))
}

// Homography solves the eight coefficients that map four source points onto
// four destination points. This is the four-corner mapping used by the screen.
func Homography(src, dst [4]Vec2) (Mat3, bool) {
	var a [8][9]float64
	for i := 0; i < 4; i++ {
		x, y := src[i].X, src[i].Y
		X, Y := dst[i].X, dst[i].Y
		a[2*i] = [9]float64{x, y, 1, 0, 0, 0, -X * x, -X * y, X}
		a[2*i+1] = [9]float64{0, 0, 0, x, y, 1, -Y * x, -Y * y, Y}
	}
	for col := 0; col < 8; col++ {
		pivot := col
		for row := col + 1; row < 8; row++ {
			if math.Abs(a[row][col]) > math.Abs(a[pivot][col]) {
				pivot = row
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return Mat3{}, false
		}
		a[col], a[pivot] = a[pivot], a[col]
		div := a[col][col]
		for j := col; j < 9; j++ {
			a[col][j] /= div
		}
		for row := 0; row < 8; row++ {
			if row == col {
				continue
			}
			factor := a[row][col]
			if factor == 0 {
				continue
			}
			for j := col; j < 9; j++ {
				a[row][j] -= factor * a[col][j]
			}
		}
	}
	return Mat3{
		{a[0][8], a[1][8], a[2][8]},
		{a[3][8], a[4][8], a[5][8]},
		{a[6][8], a[7][8], 1},
	}, true
}

func invert3(m Mat3) (Mat3, bool) {
	c00 := m[1][1]*m[2][2] - m[1][2]*m[2][1]
	c01 := m[1][2]*m[2][0] - m[1][0]*m[2][2]
	c02 := m[1][0]*m[2][1] - m[1][1]*m[2][0]
	det := m[0][0]*c00 + m[0][1]*c01 + m[0][2]*c02
	if math.Abs(det) < 1e-12 {
		return Mat3{}, false
	}
	inv := Mat3{
		{c00 / det, (m[0][2]*m[2][1] - m[0][1]*m[2][2]) / det, (m[0][1]*m[1][2] - m[0][2]*m[1][1]) / det},
		{c01 / det, (m[0][0]*m[2][2] - m[0][2]*m[2][0]) / det, (m[0][2]*m[1][0] - m[0][0]*m[1][2]) / det},
		{c02 / det, (m[0][1]*m[2][0] - m[0][0]*m[2][1]) / det, (m[0][0]*m[1][1] - m[0][1]*m[1][0]) / det},
	}
	return inv, true
}

// MapHomography applies a projective transform with the required w divide.
func MapHomography(h Mat3, p Vec2) (Vec2, bool) {
	x := h[0][0]*p.X + h[0][1]*p.Y + h[0][2]
	y := h[1][0]*p.X + h[1][1]*p.Y + h[1][2]
	w := h[2][0]*p.X + h[2][1]*p.Y + h[2][2]
	if math.Abs(w) < 1e-12 {
		return Vec2{}, false
	}
	return Vec2{x / w, y / w}, true
}
