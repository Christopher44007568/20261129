package main

import (
	"math"
	"testing"
)

func TestInclusionsContainedInGem(t *testing.T) {
	scenes := buildScenes()
	included := scenes[1]
	gem := included.Gem

	// Sample the surface of each ellipsoid in many directions; every
	// surface point must satisfy all of the gem's half-space planes.
	for _, obj := range included.Objects {
		el, ok := obj.(*Ellipsoid)
		if !ok {
			continue
		}
		for _, d := range []Vec3{
			{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0},
			{0, 0, 1}, {0, 0, -1},
			{0.577, 0.577, 0.577}, {-0.577, -0.577, -0.577},
		} {
			p := sampleEllipsoidPoint(el, d.Norm())
			for _, pl := range gem.Planes {
				if pl.Normal.Dot(p) > pl.Offset+1e-6 {
					t.Fatalf("inclusion %+v surface point %+v escapes gem", el.Center, p)
				}
			}
		}
	}
}

// sampleEllipsoidPoint returns a point on the ellipsoid surface along a
// local unit direction, transformed back into world space.
func sampleEllipsoidPoint(e *Ellipsoid, localDir Vec3) Vec3 {
	c, s := math.Cos(e.Spin), math.Sin(e.Spin)
	scaled := Vec3{
		localDir.X * e.Radius.X,
		localDir.Y * e.Radius.Y,
		localDir.Z * e.Radius.Z,
	}
	rotated := Vec3{
		c*scaled.X - s*scaled.Z,
		scaled.Y,
		s*scaled.X + c*scaled.Z,
	}
	return e.Center.Add(rotated)
}
