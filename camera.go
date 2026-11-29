package hatchlab

import "math"

type Ray struct {
	O, D Vec3
}

type Camera struct {
	Eye, Target, Up Vec3
	FovY            float64
	Width, Height   int
}

func (c Camera) basis() (forward, right, up Vec3, tanHalf, aspect float64) {
	forward = c.Target.Sub(c.Eye).Normalize()
	right = forward.Cross(c.Up).Normalize()
	up = right.Cross(forward).Normalize()
	tanHalf = math.Tan(c.FovY * 0.5)
	aspect = float64(c.Width) / float64(c.Height)
	return
}

func (c Camera) direction(px, py float64) Vec3 {
	forward, right, up, tanHalf, aspect := c.basis()
	sx := 2*px/float64(c.Width) - 1
	sy := 1 - 2*py/float64(c.Height)
	return forward.Add(right.Mul(sx * aspect * tanHalf)).Add(up.Mul(sy * tanHalf)).Normalize()
}

func (c Camera) RayAt(px, py float64) Ray {
	return Ray{O: c.Eye, D: c.direction(px, py)}
}

// DirectionDerivatives returns dD/dPixelX and dD/dPixelY for a normalized
// perspective ray. They are evaluated independently of the hit distance and
// later projected onto the surface tangent plane.
func (c Camera) DirectionDerivatives(px, py float64) (Vec3, Vec3) {
	dx := c.direction(px+0.5, py).Sub(c.direction(px-0.5, py))
	dy := c.direction(px, py+0.5).Sub(c.direction(px, py-0.5))
	return dx, dy
}

// SurfaceFootprints projects ray-direction derivatives onto the tangent plane
// at a hit. The result is the world-space size of one screen pixel along the
// surface, which is the input to the hatch band limiter.
func SurfaceFootprints(ray Ray, t float64, normal, ddx, ddy Vec3) (Vec3, Vec3) {
	denom := normal.Dot(ray.D)
	if math.Abs(denom) < 1e-7 {
		denom = math.Copysign(1e-7, denom)
	}
	project := func(dd Vec3) Vec3 {
		return dd.Sub(ray.D.Mul(normal.Dot(dd) / denom)).Mul(t)
	}
	return project(ddx), project(ddy)
}

type Hit struct {
	T float64
	P Vec3
	N Vec3
}
