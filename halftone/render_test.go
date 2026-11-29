package halftone

import (
	"image"
	"math"
	"testing"
)

// TestZeroTransformIsIdentity guards against the subtle bug where a zero-value
// Transform has Cos=Sin=0 and would collapse every point to the origin.
func TestZeroTransformIsIdentity(t *testing.T) {
	var tr Transform
	x, y := tr.ToLocal(3.5, -2.25)
	if x != 3.5 || y != -2.25 {
		t.Fatalf("zero transform mapped to (%v,%v)", x, y)
	}
}

// TestDotsRotateWithSurface renders a pleated skirt upright and rotated, and
// checks that the ink mass is carried around the rotation centre rather than
// remaining pinned to the display.
func TestDotsRotateWithSurface(t *testing.T) {
	const size = 700
	r := &Renderer{Paper: Opaque(1, 1, 1), PixelsPerMM: 12, Samples: 2}
	center := size / 2.0 / 12 // millimetres

	mk := func(angle float64) *imageLike {
		surf := Surface{
			Field:  SkirtField(40, 6),
			Screen: NewScreen(40, 15),
			Ink:    Opaque(0, 0, 0),
			Transform: Rotation(angle,
				center+math.Sin(angle)*20,
				center-math.Cos(angle)*20),
		}
		return snapshot(r.Render(size, size, []Surface{surf}))
	}

	upright := mk(0)
	rotated := mk(35 * math.Pi / 180)

	// Both renders must contain a comparable amount of ink.
	if math.Abs(upright.ink-rotated.ink) > 0.02 {
		t.Fatalf("ink mass changed under rotation: %.3f vs %.3f",
			upright.ink, rotated.ink)
	}
	// The ink centroid must move with the garment, proving the pattern is
	// attached to the surface and not fixed in screen space.
	dx := rotated.cx - upright.cx
	dy := rotated.cy - upright.cy
	if math.Hypot(dx, dy) < 5 {
		t.Fatalf("ink centroid did not move with rotation (%.2f,%.2f)", dx, dy)
	}
}

type imageLike struct {
	ink    float64
	cx, cy float64
}

func snapshot(img *image.NRGBA) *imageLike {
	out := &imageLike{}
	var weightSum, xSum, ySum float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			w := 1 - float64(c.R)/255
			weightSum += w
			xSum += w * float64(x)
			ySum += w * float64(y)
		}
	}
	out.ink = weightSum / float64(b.Dx()*b.Dy())
	if weightSum > 0 {
		out.cx = xSum / weightSum
		out.cy = ySum / weightSum
	}
	return out
}
