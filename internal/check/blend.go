package check

import (
	"math"

	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
)

// Checkerboard sRGB reflectances rendered behind transparent geometry.
const (
	CheckerLightSRGB = 0.85
	CheckerDarkSRGB  = 0.72
)

// checkerMeanLinear is the average backdrop light value in scene-linear
// space, used so per-vertex blended results are deterministic and do not
// depend on which checker square a pixel lands on.
var checkerMeanLinear = (colorspace.DecodeToLinear(CheckerLightSRGB, colorspace.SRGB) +
	colorspace.DecodeToLinear(CheckerDarkSRGB, colorspace.SRGB)) / 2

// blendVertex composites a corrected, possibly transparent vertex over
// the checkerboard mean. Input channels use srcSpace encoding; the
// returned value is an 8-bit sRGB, straight-alpha RGBA tuple.
func blendVertex(v mesh.Vertex, srcSpace colorspace.Space) [4]uint8 {
	rgb := [3]float64{v.R, v.G, v.B}
	var lin [3]float64
	for c := 0; c < 3; c++ {
		lin[c] = colorspace.DecodeToLinear(rgb[c], srcSpace)
	}
	alpha := clamp01(v.A)

	var out [4]uint8
	for c := 0; c < 3; c++ {
		composited := alpha*lin[c] + (1-alpha)*checkerMeanLinear
		display := colorspace.EncodeFromLinear(composited, colorspace.SRGB)
		out[c] = to8(display)
	}
	out[3] = to8(alpha)
	return out
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func to8(v float64) uint8 {
	v = clamp01(v)
	return uint8(math.Round(v * 255))
}

// BlendedHex renders a blended RGBA tuple as #RRGGBBAA for reports.
func BlendedHex(c [4]uint8) string {
	const hex = "0123456789abcdef"
	b := make([]byte, 9)
	b[0] = '#'
	for i, v := range c {
		b[1+2*i] = hex[v>>4]
		b[2+2*i] = hex[v&0xf]
	}
	return string(b)
}
