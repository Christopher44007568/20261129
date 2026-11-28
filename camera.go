package main

import "math"

type Camera struct {
	Pos    Vec3
	Target Vec3
	Up     Vec3
	FovY   float64
	Near   float64
	Far    float64
	Width  int
	Height int
}

func newCamera(width, height int) Camera {
	return Camera{
		Pos:    Vec3{0.6, 3.15, -8.5},
		Target: Vec3{0.0, 1.62, 16.0},
		Up:     Vec3{0, 1, 0},
		FovY:   49 * math.Pi / 180,
		Near:   0.12,
		Far:    110,
		Width:  width,
		Height: height,
	}
}

type cameraFrame struct {
	pos     Vec3
	right   Vec3
	up      Vec3
	forward Vec3
	focal   float64
	aspect  float64
	width   int
	height  int
}

func (c Camera) frame() cameraFrame {
	f := c.Target.Sub(c.Pos).Norm()
	r := f.Cross(c.Up).Norm()
	u := r.Cross(f).Norm()
	focal := float64(c.Height) / (2 * math.Tan(c.FovY*0.5))
	return cameraFrame{
		pos: c.Pos, right: r, up: u, forward: f, focal: focal,
		aspect: float64(c.Width) / float64(c.Height),
		width:  c.Width, height: c.Height,
	}
}

func (cf cameraFrame) project(p Vec3) (Vec2, float64, bool) {
	d := p.Sub(cf.pos)
	z := d.Dot(cf.forward)
	if z <= 0.12 || z > 110 {
		return Vec2{}, z, false
	}
	x := d.Dot(cf.right)
	y := d.Dot(cf.up)
	sx := float64(cf.width)/2 + cf.focal*x/z
	sy := float64(cf.height)/2 - cf.focal*y/z
	return Vec2{sx, sy}, z, true
}

func (c Camera) rayForSample(px, py, width, height int) Vec3 {
	f := c.Target.Sub(c.Pos).Norm()
	r := f.Cross(c.Up).Norm()
	u := r.Cross(f).Norm()
	ndcX := (float64(px)+0.5)/float64(width)*2 - 1
	ndcY := 1 - (float64(py)+0.5)/float64(height)*2
	tanY := math.Tan(c.FovY * 0.5)
	dir := f.Add(r.Mul(ndcX * tanY * float64(width) / float64(height))).Add(u.Mul(ndcY * tanY))
	return dir.Norm()
}
