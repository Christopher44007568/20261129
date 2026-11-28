package colorfx

import "math"

// EOTF / OETF for the sRGB (and Rec.709-style) display transfer function.
// Inputs and outputs are normalized [0,1] values.

// SRGBToLinear decodes an sRGB-encoded component into linear light.
func SRGBToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// LinearToSRGB encodes a linear-light component into the sRGB transfer curve.
func LinearToSRGB(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

// Linear RGB (D65) -> XYZ (D65) matrices.
var (
	// sRGB / Rec.709 primaries.
	SRGBToXYZ = Mat3{
		R0: Vec3{0.4123908, 0.3575843, 0.1804808},
		R1: Vec3{0.2126390, 0.7151687, 0.0721923},
		R2: Vec3{0.0193308, 0.1191948, 0.9505322},
	}
	XYZToSRGB = Mat3{
		R0: Vec3{3.2409699, -1.5373832, -0.4986108},
		R1: Vec3{-0.9692436, 1.8759675, 0.0415551},
		R2: Vec3{0.0556301, -0.2039770, 1.0569715},
	}

	// Rec.2020 primaries (scene working gamut and wide-gamut display).
	Rec2020ToXYZ = Mat3{
		R0: Vec3{0.6369580, 0.1446169, 0.1688810},
		R1: Vec3{0.2627002, 0.6779981, 0.0593017},
		R2: Vec3{0.0000000, 0.0280727, 1.0609851},
	}
	XYZToRec2020 = Mat3{
		R0: Vec3{1.7166512, -0.3556708, -0.2533663},
		R1: Vec3{-0.6666844, 1.6164812, 0.0157685},
		R2: Vec3{0.0176399, -0.0427706, 0.9425397},
	}
)

// OKLab cone-response matrices (operate on linear sRGB primaries).
var (
	linSRGBToLMS = Mat3{
		R0: Vec3{0.4122214708, 0.5363325363, 0.0514459929},
		R1: Vec3{0.2119034982, 0.6806995451, 0.1073969566},
		R2: Vec3{0.0883024619, 0.2817188376, 0.6299787005},
	}
	lmsToLinSRGB = Mat3{
		R0: Vec3{4.0767416621, -3.3077115913, 0.2309699292},
		R1: Vec3{-1.2684380046, 2.6097574011, -0.3413193965},
		R2: Vec3{-0.0041960863, -0.7034186147, 1.7076147010},
	}
	lmsToOKLab = Mat3{
		R0: Vec3{0.2104542553, 0.7936177850, -0.0040720468},
		R1: Vec3{1.9779984951, -2.4285922050, 0.4505937099},
		R2: Vec3{0.0259040371, 0.7827717662, -0.8086757660},
	}
	okLabToLMS = Mat3{
		R0: Vec3{1.0, 0.3963377774, 0.2158037573},
		R1: Vec3{1.0, -0.1055613458, -0.0638541728},
		R2: Vec3{1.0, -0.0894841775, -1.2914855480},
	}
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ClampVec3 clamps every component to [0,1].
func ClampVec3(v Vec3) Vec3 {
	return Vec3{X: clamp01(v.X), Y: clamp01(v.Y), Z: clamp01(v.Z)}
}

// InDisplayGamut reports whether linear RGB is inside [0,1] (with epsilon).
func InDisplayGamut(v Vec3) bool {
	const eps = 1e-6
	return v.X >= -eps && v.X <= 1+eps &&
		v.Y >= -eps && v.Y <= 1+eps &&
		v.Z >= -eps && v.Z <= 1+eps
}

// SRGBLinearFromEncoded converts an encoded sRGB triple to linear sRGB.
func SRGBLinearFromEncoded(r, g, b float64) Vec3 {
	return Vec3{X: SRGBToLinear(r), Y: SRGBToLinear(g), Z: SRGBToLinear(b)}
}

// Rec2020FromSRGBLinear maps a linear sRGB color into the Rec.2020 working
// gamut via XYZ. The colorimetry is preserved.
func Rec2020FromSRGBLinear(s Vec3) Vec3 {
	xyz := SRGBToXYZ.Mul(s)
	return XYZToRec2020.Mul(xyz)
}

// SRGBLinearFromRec2020 maps a linear Rec.2020 color into linear sRGB via XYZ.
func SRGBLinearFromRec2020(r Vec3) Vec3 {
	xyz := Rec2020ToXYZ.Mul(r)
	return XYZToSRGB.Mul(xyz)
}

// Rec2020ToOKLab converts linear Rec.2020 RGB to OKLab (L in ~[0,1]).
func Rec2020ToOKLab(rgb Vec3) Vec3 {
	xyz := Rec2020ToXYZ.Mul(rgb)
	linS := XYZToSRGB.Mul(xyz)
	lms0 := linSRGBToLMS.Mul(linS)
	lms := Vec3{
		X: math.Cbrt(max(lms0.X, 0)),
		Y: math.Cbrt(max(lms0.Y, 0)),
		Z: math.Cbrt(max(lms0.Z, 0)),
	}
	return lmsToOKLab.Mul(lms)
}

// OKLabToRec2020 converts OKLab back to linear Rec.2020 RGB.
func OKLabToRec2020(lab Vec3) Vec3 {
	lms0 := okLabToLMS.Mul(lab)
	lms := Vec3{X: lms0.X * lms0.X * lms0.X, Y: lms0.Y * lms0.Y * lms0.Y, Z: lms0.Z * lms0.Z * lms0.Z}
	linS := lmsToLinSRGB.Mul(lms)
	xyz := SRGBToXYZ.Mul(linS)
	return XYZToRec2020.Mul(xyz)
}

// SRGBToOKLab converts linear sRGB RGB to OKLab.
func SRGBToOKLab(rgb Vec3) Vec3 {
	lms0 := linSRGBToLMS.Mul(rgb)
	lms := Vec3{
		X: math.Cbrt(max(lms0.X, 0)),
		Y: math.Cbrt(max(lms0.Y, 0)),
		Z: math.Cbrt(max(lms0.Z, 0)),
	}
	return lmsToOKLab.Mul(lms)
}

// OKLabToSRGB converts OKLab to linear sRGB RGB.
func OKLabToSRGB(lab Vec3) Vec3 {
	lms0 := okLabToLMS.Mul(lab)
	lms := Vec3{X: lms0.X * lms0.X * lms0.X, Y: lms0.Y * lms0.Y * lms0.Y, Z: lms0.Z * lms0.Z * lms0.Z}
	return lmsToLinSRGB.Mul(lms)
}
