package main

import "math"

// Camera is a simple perspective camera.
type Camera struct {
	Eye    Vec3
	Target Vec3
	Up     Vec3
	FovY   float64 // vertical field of view, degrees
}

// FrameCamera fits a bounding box from the given view direction with a
// margin factor (1.0 = exact fit). This is the auto-framing entry point;
// its result is only as good as the bbox it is fed.
func FrameCamera(min, max Vec3, viewDir Vec3, fovYDeg, margin float64) Camera {
	center := min.Mid(max)
	radius := 0.0
	for _, c := range bboxCorners(min, max) {
		if d := c.Dist(center); d > radius {
			radius = d
		}
	}
	if radius < 1e-6 {
		radius = 1e-6
	}
	dist := radius / math.Tan(fovYDeg*math.Pi/360) * margin
	dir := viewDir.Normalized()
	return Camera{
		Eye:    center.Add(dir.Scale(dist)),
		Target: center,
		Up:     Vec3{0, 1, 0},
		FovY:   fovYDeg,
	}
}

// project maps a world point to screen coordinates (pixels).
// ok is false when the point is behind the near plane.
func (c *Camera) project(p Vec3, w, h int) (float64, float64, bool) {
	fwd := c.Target.Sub(c.Eye).Normalized()
	right := fwd.Cross(c.Up).Normalized()
	up := right.Cross(fwd)

	d := p.Sub(c.Eye)
	z := d.Dot(fwd)
	const near = 1e-3
	if z < near {
		return 0, 0, false
	}
	scale := float64(h) / 2 / math.Tan(c.FovY*math.Pi/360)
	sx := float64(w)/2 + d.Dot(right)*scale/z
	sy := float64(h)/2 - d.Dot(up)*scale/z
	return sx, sy, true
}
