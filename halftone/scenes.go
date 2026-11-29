package halftone

import "math"

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smoothstep(a, b, x float64) float64 {
	t := clamp01((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

// RampField returns a rectangular grayscale wedge in local millimetres.
// The tone grows continuously from paper white to solid black across x,
// with a soft shadow band near the right edge to show local shading.
func RampField(width, height float64) ToneField {
	return func(x, y float64) (float64, bool) {
		if x < 0 || y < 0 || x > width || y > height {
			return 0, false
		}
		tone := smoothstep(0, width, x)
		// Local lighting condition: a diffuse vertical shadow band.
		shadow := 0.18 * math.Exp(-math.Pow((x-width*0.72)/(width*0.05), 2))
		return clamp01(tone + shadow), true
	}
}

// UniformField fills a rectangle with one constant tone, useful for tests
// and for the fixed-frequency comparison panels.
func UniformField(width, height, tone float64) ToneField {
	return func(x, y float64) (float64, bool) {
		if x < 0 || y < 0 || x > width || y > height {
			return 0, false
		}
		return clamp01(tone), true
	}
}

// SkirtField describes an A-line skirt with pressed pleats.
//
// Local coordinates have the waist at y=0 and the hem at y=length.
// Pleat shading is computed from the local x position, so when the surface
// transform rotates the skirt, both the shading and the halftone dots
// rotate with the fabric.
func SkirtField(length float64, pleats int) ToneField {
	waistHalfWidth := length * 0.16
	hemHalfWidth := length * 0.42
	waistBand := length * 0.08
	hemBand := length * 0.07

	return func(x, y float64) (float64, bool) {
		if y < 0 || y > length {
			return 0, false
		}
		halfWidth := waistHalfWidth + (hemHalfWidth-waistHalfWidth)*(y/length)
		if math.Abs(x) > halfWidth {
			return 0, false
		}

		// Map the local width to a normalized fabric coordinate in [-1,1],
		// keeping pleats anchored to the garment rather than the screen.
		u := x / halfWidth
		fold := math.Cos(float64(pleats) * math.Pi * u)
		ridge := (fold + 1) * 0.5 // 0 in a valley, 1 on a ridge

		// Valleys catch less light; ridges face the light source.
		tone := 0.52 - 0.24*ridge

		// Gentle vertical falloff plus darker waistband and hem.
		tone += 0.05 * (y / length)
		if y < waistBand {
			tone = 0.62 - 0.1*ridge
		}
		if y > length-hemBand {
			tone = clamp01(tone + 0.14)
		}

		// Soft side shading inside the silhouette.
		tone += 0.1 * math.Abs(u) * math.Abs(u)
		return clamp01(tone), true
	}
}
