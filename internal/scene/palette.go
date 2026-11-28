package scene

import "gamutmap/internal/colorfx"

// KeyColor is a protected route/warning color stored in the display's native
// encoded sRGB space. It is reproduced byte-identically on both panels.
type KeyColor struct {
	EncodedR uint8
	EncodedG uint8
	EncodedB uint8
}

// Protected key colors (sRGB-encoded). Their hues stay far apart so the blue
// route and amber warning never become ambiguous, even after background
// desaturation on the ordinary display.
var (
	RouteCoreColor   = KeyColor{0x1F, 0x6F, 0xE0} // strong blue
	RouteEdgeColor   = KeyColor{0x12, 0x1B, 0x2E} // near-black blue outline
	WarningFillColor = KeyColor{0xF5, 0xA6, 0x12} // amber
	WarningEdgeColor = KeyColor{0x2A, 0x1C, 0x05} // dark brown outline
)

// rec2020 builds a normalized linear Rec.2020 color from an sRGB hex triple.
// The result is expressed in absolute luminance (nits), where SDR reference
// white is 100 cd/m^2.
func rec2020(hexR, hexG, hexB int) [3]float64 {
	lin := colorfx.SRGBLinearFromEncoded(
		float64(hexR)/255,
		float64(hexG)/255,
		float64(hexB)/255,
	)
	wide := colorfx.Rec2020FromSRGBLinear(lin)
	return [3]float64{
		wide.X * colorfx.SDRWhiteNits,
		wide.Y * colorfx.SDRWhiteNits,
		wide.Z * colorfx.SDRWhiteNits,
	}
}

// wideOnly defines a saturated color that lies outside sRGB, demonstrating the
// wider Rec.2020 volume. The value is pushed toward a Rec.2020 primary and
// normalized so it stays valid linear light while being unrepresentable on the
// ordinary panel.
func wideOnly(r, g, b float64) [3]float64 {
	return [3]float64{
		r * colorfx.SDRWhiteNits,
		g * colorfx.SDRWhiteNits,
		b * colorfx.SDRWhiteNits,
	}
}

// Background palette in linear Rec.2020 (normalized to SDR white = 1.0).
var (
	colPaper = rec2020(0xEC, 0xE7, 0xDA)
	colWater = rec2020(0x2E, 0x7D, 0x9E)
	colPark  = rec2020(0x3C, 0x8A, 0x4E)
	colUrban = rec2020(0xB8, 0xB2, 0xA6)
	colRoad  = rec2020(0xFB, 0xF7, 0xEE)
	// Highly saturated teal neighborhood: inside Rec.2020 but outside sRGB.
	colNeonTeal = wideOnly(0.05, 0.95, 0.78)
	// Vivid magenta district, also beyond the sRGB gamut.
	colNeonMagenta = wideOnly(0.82, 0.12, 0.72)
)
