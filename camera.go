package main

import "math"

type Camera struct {
	Pos      Vec3
	Target   Vec3
	Up       Vec3
	FovY     float64
	Aspect   float64
	Near     float64
	Far      float64
	right    Vec3
	forward  Vec3
	up       Vec3
	tanHalfX float64
	tanHalfY float64
}

func newCamera(pos, target, up Vec3, fovYDeg, near, far float64, aspect float64) Camera {
	c := Camera{
		Pos:    pos,
		Target: target,
		Up:     up,
		FovY:   fovYDeg * math.Pi / 180,
		Aspect: aspect,
		Near:   near,
		Far:    far,
	}
	c.forward = target.Sub(pos).Norm()
	c.right = c.forward.Cross(up).Norm()
	if c.right.Len() < 1e-9 {
		c.right = Vec3{1, 0, 0}
	}
	c.up = c.right.Cross(c.forward).Norm()
	c.tanHalfY = math.Tan(c.FovY * 0.5)
	c.tanHalfX = c.tanHalfY * aspect
	return c
}

func (c Camera) toCamera(p Vec3) Vec3 {
	d := p.Sub(c.Pos)
	return Vec3{d.Dot(c.right), d.Dot(c.up), d.Dot(c.forward)}
}

func (c Camera) project(p Vec3, width, height int) (float64, float64, float64, bool) {
	v := c.toCamera(p)
	if v.Z < c.Near || v.Z > c.Far {
		return 0, 0, 0, false
	}
	nx := (v.X / v.Z) / c.tanHalfX
	ny := (v.Y / v.Z) / c.tanHalfY
	x := (nx*0.5 + 0.5) * float64(width)
	y := (0.5 - ny*0.5) * float64(height)
	return x, y, v.Z, true
}

func (c Camera) rayDir(px, py float64, width, height int) Vec3 {
	nx := (px/float64(width))*2 - 1
	ny := 1 - (py/float64(height))*2
	dir := c.forward.
		Add(c.right.Mul(nx * c.tanHalfX)).
		Add(c.up.Mul(ny * c.tanHalfY))
	return dir.Norm()
}

type viewPlane struct {
	n Vec3
	d float64
}

func (p viewPlane) distance(v Vec3) float64 {
	return p.n.Dot(v) + p.d
}

func (c Camera) clipPlanes() []viewPlane {
	return []viewPlane{
		{n: Vec3{0, 0, 1}, d: -c.Near},
		{n: Vec3{0, 0, -1}, d: c.Far},
		{n: Vec3{1, 0, c.tanHalfX}, d: 0},
		{n: Vec3{-1, 0, c.tanHalfX}, d: 0},
		{n: Vec3{0, 1, c.tanHalfY}, d: 0},
		{n: Vec3{0, -1, c.tanHalfY}, d: 0},
	}
}
