// Package halftone implements an AM (amplitude-modulated) halftone renderer
// that works in physical millimetre coordinates rather than screen pixels.
//
// The screen is attached to a surface's local coordinate system: when the
// surface is rotated, each sample point is transformed back into surface
// space before the screen is evaluated, so the dots move with the surface
// instead of staying pinned to the screen.
package halftone

import (
	"image/color"
	"math"
)

// RGBA is a straight-alpha sRGB color with channels in [0,1].
type RGBA struct {
	R, G, B, A float64
}

// Opaque builds an opaque color.
func Opaque(r, g, b float64) RGBA { return RGBA{r, g, b, 1} }

func (c RGBA) ToNRGBA() color.NRGBA {
	clamp := func(v float64) uint8 {
		switch {
		case v < 0:
			return 0
		case v > 1:
			return 255
		default:
			return uint8(math.Round(v * 255))
		}
	}
	return color.NRGBA{clamp(c.R), clamp(c.G), clamp(c.B), clamp(c.A)}
}

// blendPaper mixes ink onto paper using the ink's coverage fraction f in [0,1].
func blendPaper(paper, ink RGBA, f float64) RGBA {
	a := ink.A * f
	return RGBA{
		R: paper.R*(1-a) + ink.R*a,
		G: paper.G*(1-a) + ink.G*a,
		B: paper.B*(1-a) + ink.B*a,
		A: paper.A*(1-a) + a,
	}
}

// Transform maps a surface's local coordinates into world (physical) space.
// world = R(local) + t. The zero value is the identity transform.
type Transform struct {
	Cos, Sin float64
	Tx, Ty   float64
}

// Rotation builds a transform rotating by angle radians then translating.
func Rotation(angle, tx, ty float64) Transform {
	return Transform{Cos: math.Cos(angle), Sin: math.Sin(angle), Tx: tx, Ty: ty}
}

// ToLocal converts a world-space millimetre point into surface-local space.
func (tr Transform) ToLocal(x, y float64) (float64, float64) {
	if tr.Cos == 0 && tr.Sin == 0 && tr.Tx == 0 && tr.Ty == 0 {
		return x, y
	}
	dx, dy := x-tr.Tx, y-tr.Ty
	return tr.Cos*dx + tr.Sin*dy, -tr.Sin*dx + tr.Cos*dy
}

// Screen is a rotated AM screen defined in physical units.
type Screen struct {
	Frequency float64 // lines per inch (LPI), physical
	Angle     float64 // screen angle in radians, relative to the surface
	cos       float64
	sin       float64
	pitch     float64 // dot-centre spacing in millimetres
}

// NewScreen creates a screen with the given LPI and angle in degrees.
func NewScreen(lpi, angleDegrees float64) *Screen {
	r := angleDegrees * math.Pi / 180
	return &Screen{
		Frequency: lpi,
		Angle:     r,
		cos:       math.Cos(r),
		sin:       math.Sin(r),
		pitch:     25.4 / lpi,
	}
}

// Pitch returns the physical dot-centre spacing in millimetres.
func (s *Screen) Pitch() float64 { return s.pitch }

// inkFraction reports the ink coverage at one physical surface point for the
// requested tone t in [0,1]. Dots grow from cell centres; beyond tone 0.5
// the cells merge and white holes shrink toward the corners.
func (s *Screen) inkFraction(x, y, t float64) float64 {
	u := s.cos*x - s.sin*y
	v := s.sin*x + s.cos*y
	fu := wrap01(u/s.pitch - math.Floor(u/s.pitch))
	fv := wrap01(v/s.pitch - math.Floor(v/s.pitch))

	// Distances stay in unscaled cell units (one cell spans 1.0 per axis).
	// With this normalization both the dot disc and the corner white-hole
	// model conserve area exactly at every screen angle.
	dcx := fu - 0.5
	dcy := fv - 0.5
	centerDist := math.Hypot(dcx, dcy)
	if t <= 0.5 {
		// Isolated circular dots: a disc whose area is fraction t of the cell.
		radius := math.Sqrt(t / math.Pi)
		if centerDist >= radius {
			return 0
		}
		return 1
	}

	// Merged dots leave circular white holes around the four cell corners.
	// The four quarter-discs together carry the white area fraction 1-t.
	dx := math.Min(fu, 1-fu)
	dy := math.Min(fv, 1-fv)
	cornerDist := math.Hypot(dx, dy)
	whiteRadius := math.Sqrt((1 - t) / math.Pi)
	if cornerDist >= whiteRadius {
		return 1
	}
	return 0
}

// wrap01 folds a fractional cell coordinate into [0,1), which is required
// for negative world coordinates produced by screen rotation and the
// inverse transform of a rotated surface.
func wrap01(f float64) float64 {
	f -= math.Floor(f)
	if f < 0 {
		f += 1
	}
	return f
}

// ToneField maps a surface-local millimetre point to (tone, ok). ok is false
// outside the surface, which then shows the plain paper.
type ToneField func(lx, ly float64) (tone float64, ok bool)

// Surface carries geometry, shading and its own screen placement.
type Surface struct {
	Field     ToneField
	Transform Transform
	Screen    *Screen
	Ink       RGBA
	DotGain   float64 // tone value increase at 50%, e.g. 0.12
}

// Renderer rasterizes surfaces into an image using a fixed physical scale.
type Renderer struct {
	Paper       RGBA
	PixelsPerMM float64
	Samples     int // sub-pixel samples per axis (1, 2, 4, ...)
}

// applyGain applies a simple tone-value-increase curve.
func applyGain(t, gain float64) float64 {
	t += gain * 4 * t * (1 - t)
	return math.Max(0, math.Min(1, t))
}
