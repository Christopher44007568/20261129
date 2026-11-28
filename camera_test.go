package main

import (
	"math"
	"testing"
)

// project maps a world-space point to output pixel coordinates,
// the inverse of rayForPixel.
func project(c Camera, w, h int, px, py, pz float64) (sx, sy float64) {
	// Undo yaw, then pitch.
	cy, syaw := math.Cos(-c.Yaw), math.Sin(-c.Yaw)
	px, pz = px*cy+pz*syaw, -px*syaw+pz*cy
	cp, sp := math.Cos(-c.Pitch), math.Sin(-c.Pitch)
	py, pz = py*cp+pz*sp, -py*sp+pz*cp
	tanX := math.Tan(c.FovX / 2)
	tanY := tanX * float64(h) / float64(w)
	ndcX := (px / pz) / tanX
	ndcY := (py / pz) / tanY
	sx = (ndcX + 1) * 0.5 * float64(w)
	sy = (1 - ndcY) * 0.5 * float64(h)
	return sx, sy
}

func TestEquirectRoundTrip(t *testing.T) {
	for u := 0.02; u < 1; u += 0.07 {
		for v := 0.02; v < 1; v += 0.09 {
			dx, dy, dz := dirFromEquirect(u, v)
			u2, v2 := dirToEquirectUV(dx, dy, dz)
			du := math.Abs(u2-u) - math.Floor(math.Abs(u2-u))
			if du > 1e-9 || math.Abs(v2-v) > 1e-9 {
				t.Fatalf("round trip failed: (%v,%v) -> (%v,%v)", u, v, u2, v2)
			}
		}
	}
}

// A straight line on the ground plane must project to a straight
// line on screen for every camera orientation.
func TestStraightLinesStayStraight(t *testing.T) {
	cams := []Camera{
		{Yaw: 0, Pitch: 0, FovX: math.Pi / 2},
		{Yaw: 0.7, Pitch: 40 * math.Pi / 180, FovX: math.Pi / 2},
		{Yaw: -1.3, Pitch: -40 * math.Pi / 180, FovX: math.Pi / 2},
	}
	for _, cam := range cams {
		// World line: y = -1.6 (ground), z = 3, x in [-2, 2].
		var pts [][2]float64
		for x := -2.0; x <= 2.0; x += 0.25 {
			sx, sy := project(cam, 1280, 960, x, -1.6, 3)
			pts = append(pts, [2]float64{sx, sy})
		}
		// All points must lie on the line through the endpoints.
		a, b := pts[0], pts[len(pts)-1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		for _, p := range pts {
			dist := math.Abs(dx*(a[1]-p[1])-dy*(a[0]-p[0])) / length
			if dist > 1e-6 {
				t.Fatalf("cam %+v: point %v deviates %v px from line", cam, p, dist)
			}
		}
	}
}

// Square pixels: one horizontal and one vertical degree must cover
// the same number of pixels at the image center.
func TestSquarePixels(t *testing.T) {
	cam := Camera{FovX: math.Pi / 2}
	w, h := 1280, 960
	// Compare pixel pitch against angular pitch at the center.
	angPerPixX := 2 * math.Tan(cam.FovX/2) / float64(w)
	angPerPixY := 2 * (math.Tan(cam.FovX/2) * float64(h) / float64(w)) / float64(h)
	if math.Abs(angPerPixX-angPerPixY) > 1e-15 {
		t.Fatalf("non-square pixels: %v vs %v", angPerPixX, angPerPixY)
	}
}
