// Package colorspace defines color-space declarations and the exact
// linear <-> sRGB transfer functions used by the checker and renderer.
package colorspace

import (
	"math"
	"strings"
)

// Space describes how the raw vertex color channels are encoded.
type Space int

const (
	// Unknown means the mesh carried no parseable color-space declaration.
	Unknown Space = iota
	// SRGB means channels are encoded with the IEC 61966-2-1 transfer curve.
	SRGB
	// Linear means channels store scene-linear light values directly.
	Linear
)

// String returns the canonical declaration spelling of a space.
func (s Space) String() string {
	switch s {
	case SRGB:
		return "sRGB"
	case Linear:
		return "Linear"
	default:
		return "Unknown"
	}
}

// Parse reads a color-space declaration token. Empty or unrecognized
// values resolve to Unknown so callers can treat them as "not declared".
func Parse(token string) Space {
	switch strings.ToLower(strings.TrimSpace(token)) {
	case "srgb", "srgb_iec61966", "gamma2.2", "gamma2.4":
		return SRGB
	case "linear", "linear_rgb", "scenelinear":
		return Linear
	default:
		return Unknown
	}
}

// DecodeToLinear converts one channel from its declared encoding to
// scene-linear light. Unknown declarations are assumed sRGB on input,
// matching the common DCC export default.
func DecodeToLinear(v float64, space Space) float64 {
	if space == Linear {
		return v
	}
	return sRGBToLinear(v)
}

// EncodeFromLinear converts one scene-linear channel back to an encoding.
func EncodeFromLinear(v float64, space Space) float64 {
	if space == Linear {
		return v
	}
	return linearTosRGB(v)
}

// sRGBToLinear applies the sRGB electro-optical transfer function inverse.
func sRGBToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	sign := 1.0
	if c < 0 {
		sign = -1.0
		c = -c
	}
	return sign * math.Pow((c+0.055)/1.055, 2.4)
}

// linearTosRGB applies the sRGB opto-electronic transfer function.
func linearTosRGB(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	sign := 1.0
	if c < 0 {
		sign = -1.0
		c = -c
	}
	return sign * (1.055*math.Pow(c, 1.0/2.4) - 0.055)
}
