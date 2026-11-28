package main

import "math"

// Camera is a pinhole camera placed at the panorama origin.
// Yaw and Pitch are in radians; FovX is the horizontal field of view.
type Camera struct {
	Yaw, Pitch float64
	FovX       float64
}

// rayForPixel returns the world-space ray direction for an output pixel.
// The vertical FOV is derived from FovX and the aspect ratio, so pixels
// stay square and edges are never stretched horizontally.
func (c Camera) rayForPixel(px, py, w, h int) (dx, dy, dz float64) {
	tanX := math.Tan(c.FovX / 2)
	tanY := tanX * float64(h) / float64(w)
	ndcX := 2*(float64(px)+0.5)/float64(w) - 1
	ndcY := 1 - 2*(float64(py)+0.5)/float64(h)
	// Camera-space ray through the pinhole.
	rx := ndcX * tanX
	ry := ndcY * tanY
	rz := 1.0
	// Pitch about the camera X axis (positive pitch looks up),
	// then yaw about world Y.
	cp, sp := math.Cos(c.Pitch), math.Sin(c.Pitch)
	ry, rz = ry*cp+rz*sp, -ry*sp+rz*cp
	cy, sy := math.Cos(c.Yaw), math.Sin(c.Yaw)
	rx, rz = rx*cy+rz*sy, -rx*sy+rz*cy
	l := math.Sqrt(rx*rx + ry*ry + rz*rz)
	return rx / l, ry / l, rz / l
}

// dirToEquirectUV maps a unit direction back to equirectangular UV.
// This is the exact inverse of dirFromEquirect, which is what keeps
// straight world lines straight in the perspective reprojection.
func dirToEquirectUV(dx, dy, dz float64) (u, v float64) {
	lon := math.Atan2(dx, dz)
	lat := math.Asin(clamp(dy, -1, 1))
	u = 0.5 + lon/(2*math.Pi)
	v = 0.5 - lat/math.Pi
	return u, v
}

// Render cuts a perspective view of size w x h out of the panorama.
func (c Camera) Render(pano *HDRImage, w, h int) *HDRImage {
	out := NewHDRImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy, dz := c.rayForPixel(x, y, w, h)
			u, v := dirToEquirectUV(dx, dy, dz)
			r, g, b := pano.Sample(u, v)
			out.Set(x, y, r, g, b)
		}
	}
	return out
}
