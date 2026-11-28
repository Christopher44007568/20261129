package colorfx

import "math"

// Reference white for scene-referred / display-referred SDR content (cd/m^2).
const SDRWhiteNits = 100.0

// Display describes the physical color volume being simulated.
type Display struct {
	Name      string
	Gamut     Gamut
	PeakNits  float64 // maximum luminance the panel can reach
	BgChroma  float64 // background chroma retention factor (0..1)
	WhiteNits float64 // SDR reference white luminance
	// WhiteLevel is the normalized linear signal that SDR reference white is
	// rendered at. Headroom (1 - WhiteLevel) is reserved for HDR highlights.
	WhiteLevel float64
}

// WideGamut returns a Rec.2020 / high-luminance panel model.
func WideGamut() Display {
	return Display{
		Name:       "WIDE_REC2020",
		Gamut:      Rec2020Gamut,
		PeakNits:   600,
		BgChroma:   1.0,
		WhiteNits:  SDRWhiteNits,
		WhiteLevel: 0.67, // reserve headroom for above-white highlights
	}
}

// SRGB returns an ordinary sRGB / standard-luminance panel model.
func SRGB() Display {
	return Display{
		Name:       "SRGB",
		Gamut:      SRGBGamut,
		PeakNits:   100,
		BgChroma:   0.7,
		WhiteNits:  SDRWhiteNits,
		WhiteLevel: 1.0, // SDR white is the panel peak: no HDR headroom
	}
}

// ToneCurve applies display-specific luminance remapping. Input is scene
// linear light normalized so 1.0 == SDR reference white; output is the panel's
// normalized linear signal in [0,1], where 1.0 is the panel peak.
//
// Diffuse light up to SDR white is scaled linearly to WhiteLevel. Above white
// a rational shoulder compresses HDR highlights so infinite scene luminance
// converges to, but never exceeds, the panel peak. A larger shoulder factor
// rolls off more gently, retaining more highlight gradation on the HDR panel.
type ToneCurve struct {
	whiteLevel float64
	shoulder   float64
}

// NewToneCurve builds the remapping curve for a display.
func NewToneCurve(d Display) ToneCurve {
	// Smaller factor => gentler shoulder (HDR panel); larger => faster roll-off.
	shoulder := 0.18
	if d.Gamut == SRGBGamut {
		shoulder = 0.5
	}
	return ToneCurve{whiteLevel: d.WhiteLevel, shoulder: shoulder}
}

// Apply remaps one normalized linear-light value into the display range.
func (t ToneCurve) Apply(x float64) float64 {
	if x <= 1.0 {
		return t.whiteLevel * x
	}
	over := x - 1.0
	headroom := 1.0 - t.whiteLevel
	return t.whiteLevel + headroom*over/(over+t.shoulder)
}

// RemapLuminance scales a linear RGB color so its luminance follows the tone
// curve while its chromaticity (ratios of primaries) is preserved.
func (t ToneCurve) RemapLuminance(rgb Vec3, lum func(Vec3) float64) Vec3 {
	lin := lum(rgb)
	if lin <= 0 {
		return rgb
	}
	mapped := t.Apply(lin)
	scale := mapped / lin
	return Vec3{X: rgb.X * scale, Y: rgb.Y * scale, Z: rgb.Z * scale}
}

// Rec2020Luminance returns relative luminance using Rec.2020 coefficients.
func Rec2020Luminance(rgb Vec3) float64 {
	return 0.2627*rgb.X + 0.6780*rgb.Y + 0.0593*rgb.Z
}

// Encode8Bit converts a normalized linear value to an 8-bit encoded component.
func Encode8Bit(linear float64) uint8 {
	return uint8(math.Round(clamp01(LinearToSRGB(linear)) * 255.0))
}
