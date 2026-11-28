package geom

import "math"

type Camera struct {
	Position Vec3
	Yaw      float64
	Pitch    float64
	FOVY     float64
	Aspect   float64
	Near     float64
	Far      float64
}

type CameraPoint struct {
	X, Y, Z float64
}

func (c Camera) Basis() (forward, right, up Vec3) {
	cp := math.Cos(c.Pitch)
	sp := math.Sin(c.Pitch)
	forward = Vec3{
		X: math.Sin(c.Yaw) * cp,
		Y: sp,
		Z: math.Cos(c.Yaw) * cp,
	}.Normalized()
	right = Vec3{X: math.Cos(c.Yaw), Y: 0, Z: -math.Sin(c.Yaw)}
	up = Cross(forward, right).Normalized()
	return forward, right, up
}

func (c Camera) ToCamera(p Vec3) CameraPoint {
	forward, right, up := c.Basis()
	d := p.Sub(c.Position)
	return CameraPoint{
		X: Dot(d, right),
		Y: Dot(d, up),
		Z: Dot(d, forward),
	}
}

func (c Camera) Frustum() Frustum {
	forward, right, up := c.Basis()
	near := math.Max(c.Near, 1e-4)
	far := math.Max(c.Far, near+1e-3)
	fovY := math.Max(1e-3, math.Min(c.FOVY, math.Pi-1e-3))
	aspect := math.Max(c.Aspect, 1e-3)
	tanY := math.Tan(fovY * 0.5)
	tanX := tanY * aspect

	planes := []Plane{
		PlaneThrough(c.Position.Add(forward.Mul(near)), forward, "near"),
		PlaneThrough(c.Position.Add(forward.Mul(far)), forward.Mul(-1), "far"),
		PlaneThrough(c.Position, forward.Mul(tanX).Add(right), "left"),
		PlaneThrough(c.Position, forward.Mul(tanX).Sub(right), "right"),
		PlaneThrough(c.Position, forward.Mul(tanY).Add(up), "bottom"),
		PlaneThrough(c.Position, forward.Mul(tanY).Sub(up), "top"),
	}
	return Frustum{Planes: planes}
}
