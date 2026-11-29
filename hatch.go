package hatchlab

import "math"

// HatchFrame describes a world-scale parameterization on a surface:
//
//	u(p) = dot(p, U) + UOffset
//	v(p) = dot(p, V) + VOffset
//
// U and V are world-space gradients, not normalized screen coordinates.
// Moving the camera therefore moves the pattern across pixels, while the
// spacing on the object remains defined in world units.
type HatchFrame struct {
	U, V             Vec3
	UOffset, VOffset float64
}

func (f HatchFrame) Coords(p Vec3) (float64, float64) {
	return p.Dot(f.U) + f.UOffset, p.Dot(f.V) + f.VOffset
}

// HatchLine is one family of parallel ink lines.
type HatchLine struct {
	Angle    float64
	Period   float64
	Width    float64
	GateLow  float64
	GateHigh float64
	Weight   float64
}

type HatchStyle struct {
	Lines     []HatchLine
	MaxInk    float64
	PaperWash float64
}

type HatchSample struct {
	Coverage float64
	PeriodPx float64
	Layers   [4]float64
}

// SampleHatch evaluates world-anchored cross-hatching with a screen-space
// derivative filter. dpdx/dpdy are the world-space surface footprints of one
// pixel on the two screen axes.
//
// The pattern phase depends only on world coordinates. The derivatives are
// used solely to band-limit it: when a line period approaches the pixel
// period, the crisp line smoothly approaches its area-average duty cycle.
// This is what prevents object scaling from collapsing a surface to black.
func SampleHatch(
	frame HatchFrame,
	p Vec3,
	dpdx, dpdy Vec3,
	style HatchStyle,
	darkness float64,
) HatchSample {
	u, v := frame.Coords(p)
	var out HatchSample
	out.PeriodPx = math.Inf(1)

	covered := 0.0
	for i, line := range style.Lines {
		if i >= len(out.Layers) || line.Period <= 1e-12 || line.Width <= 0 {
			continue
		}
		c, s := math.Cos(line.Angle), math.Sin(line.Angle)
		value := (u*c + v*s) / line.Period
		grad := frame.U.Mul(c / line.Period).Add(frame.V.Mul(s / line.Period))

		qx := dpdx.Dot(grad)
		qy := dpdy.Dot(grad)
		freq := math.Hypot(qx, qy)
		if freq < 1e-10 {
			freq = 1e-10
		}
		periodPx := 1 / freq
		out.PeriodPx = math.Min(out.PeriodPx, periodPx)

		// Distance to the nearest integer phase, in phase cycles and pixels.
		distance := math.Abs(fract(value+0.5) - 0.5)
		distancePx := distance / freq
		halfWidthPx := 0.5 * (line.Width / line.Period) / freq
		edgePx := math.Max(0.55, math.Min(1.35, 0.11*periodPx))
		crisp := 1 - smoothstep(
			math.Max(0, halfWidthPx-edgePx*0.5),
			halfWidthPx+edgePx*0.5,
			distancePx,
		)

		// Integrate sub-pixel periods to the exact line duty cycle instead of
		// letting a shared pixel become 100% ink.
		duty := clamp(line.Width/line.Period, 0, 0.92)
		lod := smoothstep(1.7, 3.7, periodPx)
		mask := mix(duty, crisp, lod)

		gate := smoothstep(line.GateLow, line.GateHigh, darkness)
		layerInk := clamp(mask*gate*line.Weight, 0, 0.92)
		out.Layers[i] = layerInk
		covered = 1 - (1-covered)*(1-layerInk)
	}

	// A small tone wash keeps the paper from looking cut out, but the line
	// contribution is deliberately capped: more zoom must never mean black.
	wash := style.PaperWash * smoothstep(0.0, 0.9, darkness)
	out.Coverage = clamp(1-(1-wash)*(1-covered), 0, style.MaxInk)
	return out
}
