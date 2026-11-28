package render

import (
	"gamutmap/internal/colorfx"
	"gamutmap/internal/scene"
)

// Encoded is an sRGB-transfer-encoded 8-bit display triple.
type Encoded struct {
	R, G, B uint8
}

// keyEncoded converts a protected key color to the panel encoding. Key colors
// live in sRGB, which both panels can reproduce, so the bytes are identical.
func keyEncoded(k scene.KeyColor) Encoded {
	return Encoded{R: k.EncodedR, G: k.EncodedG, B: k.EncodedB}
}

// Renderer turns the device-neutral scene into the signal for one display.
type Renderer struct {
	display colorfx.Display
	curve   colorfx.ToneCurve
}

// NewRenderer builds the per-display processing pipeline.
func NewRenderer(d colorfx.Display) *Renderer {
	return &Renderer{display: d, curve: colorfx.NewToneCurve(d)}
}

// processBackground runs the full display-mapping chain on a non-key sample.
// Input is absolute linear Rec.2020 (nits); output is encoded 8-bit display RGB.
func (r *Renderer) processBackground(p scene.Pixel) Encoded {
	// Normalize absolute luminance to display-referred units (1.0 = SDR white).
	rgb := colorfx.Vec3{
		X: p.R / colorfx.SDRWhiteNits,
		Y: p.G / colorfx.SDRWhiteNits,
		Z: p.B / colorfx.SDRWhiteNits,
	}

	// 1. Luminance remapping: soft-knee tone curve, chromaticity preserved.
	rgb = r.curve.RemapLuminance(rgb, colorfx.Rec2020Luminance)

	// 2. Move from the Rec.2020 working space into the panel gamut.
	if r.display.Gamut == colorfx.SRGBGamut {
		rgb = colorfx.SRGBLinearFromRec2020(rgb)
		// 3. Background desaturation only on the ordinary panel.
		rgb = colorfx.Desaturate(rgb, colorfx.SRGBGamut, r.display.BgChroma)
	}

	// 4. Gamut compression at constant OKLab hue/lightness; never clip blindly.
	rgb = colorfx.CompressToGamut(rgb, r.display.Gamut)

	return encode(rgb)
}

// processKey maps a protected route/warning sample. Its encoded value is fixed
// on both panels, guaranteeing the route never changes color.
func (r *Renderer) processKey(p scene.Pixel) Encoded {
	switch p.Layer {
	case scene.LayerRouteCore:
		return keyEncoded(scene.RouteCoreColor)
	case scene.LayerRouteEdge:
		return keyEncoded(scene.RouteEdgeColor)
	case scene.LayerWarningFill:
		return keyEncoded(scene.WarningFillColor)
	case scene.LayerWarningEdge:
		return keyEncoded(scene.WarningEdgeColor)
	default:
		return r.processBackground(p)
	}
}

func encode(linear colorfx.Vec3) Encoded {
	return Encoded{
		R: colorfx.Encode8Bit(linear.X),
		G: colorfx.Encode8Bit(linear.Y),
		B: colorfx.Encode8Bit(linear.Z),
	}
}
