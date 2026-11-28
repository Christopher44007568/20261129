package main

import (
	"math"
)

// renderFrame draws one pose as a small character: a body, a head and an
// arm rotated by Angle, offset by (X, Y). Pure stdlib rasterization.
func renderFrame(s Sample, w, h int) *Canvas {
	c := newCanvas(w, h, colPanel)
	ground := h * 4 / 5
	c.fillRect(0, ground, w, 2, colGround)

	cx := w/2 + int(math.Round(s.X))
	hipY := ground - int(math.Round(s.Y)) - h/4

	// legs
	c.thickLine(cx, hipY, cx-w/10, ground, 1, colBody)
	c.thickLine(cx, hipY, cx+w/10, ground, 1, colBody)
	// torso
	shY := hipY - h/4
	c.thickLine(cx, hipY, cx, shY, 2, colBody)
	// head
	c.fillCircle(cx, shY-h/10, h/12+2, colBody)
	// arm: rotated by Angle around the shoulder; this is what the seam
	// check watches, so a discontinuity is plainly visible.
	rad := s.Angle * math.Pi / 180
	armLen := float64(h) * 0.30
	ax := cx + int(math.Round(armLen*math.Cos(rad)))
	ay := shY - int(math.Round(armLen*math.Sin(rad)))
	c.thickLine(cx, shY, ax, ay, 2, colArm)
	c.fillCircle(ax, ay, 3, colArm)
	return c
}

// scaleCanvas nearest-neighbor scales src into a w x h canvas.
func scaleCanvas(src *Canvas, w, h int) *Canvas {
	dst := newCanvas(w, h, colPanel)
	sb := src.img.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			sy := sb.Min.Y + y*sb.Dy()/h
			dst.set(x, y, src.img.RGBAAt(sx, sy))
		}
	}
	return dst
}
