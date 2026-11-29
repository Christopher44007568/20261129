package main

import "math"

// Camera is a pinhole camera orbiting a target.
type Camera struct {
	Origin Vec3
	Target Vec3
	Up     Vec3
	FOV    float64
	Aspect float64
	right  Vec3
	up     Vec3
	halfH  float64
	halfW  float64
}

func NewCamera(target Vec3, dist, yaw, pitch, fovDeg, aspect float64) *Camera {
	cp, sp := math.Cos(pitch), math.Sin(pitch)
	dir := Vec3{
		cp * math.Sin(yaw),
		sp,
		cp * math.Cos(yaw),
	}
	origin := target.Add(dir.Scale(dist))
	c := &Camera{
		Origin: origin,
		Target: target,
		Up:     Vec3{0, 1, 0},
		FOV:    fovDeg,
		Aspect: aspect,
	}
	forward := target.Sub(origin).Norm()
	c.right = forward.Cross(c.Up).Norm()
	c.up = c.right.Cross(forward).Norm()
	c.halfH = math.Tan(deg2rad(fovDeg) / 2)
	c.halfW = c.halfH * aspect
	return c
}

// RayAt builds a ray for normalized screen coordinates in [-1,1].
func (c *Camera) RayAt(u, v float64) Ray {
	forward := c.Target.Sub(c.Origin).Norm()
	dir := forward.
		Add(c.right.Scale(u * c.halfW)).
		Add(c.up.Scale(v * c.halfH)).
		Norm()
	return Ray{Origin: c.Origin, Dir: dir}
}
