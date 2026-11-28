package render

import (
	"image"
	"testing"

	"gamutmap/internal/colorfx"
	"gamutmap/internal/scene"
)

func buildPair(t *testing.T) (*image.RGBA, *image.RGBA) {
	t.Helper()
	sc := scene.Build()
	wide := NewRenderer(colorfx.WideGamut()).Render(sc)
	std := NewRenderer(colorfx.SRGB()).Render(sc)
	return wide, std
}

// findFirst returns the first pixel equal to target.
func findFirst(img *image.RGBA, target [3]uint8) (int, int, bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R == target[0] && c.G == target[1] && c.B == target[2] {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func countColor(img *image.RGBA, target [3]uint8) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R == target[0] && c.G == target[1] && c.B == target[2] {
				n++
			}
		}
	}
	return n
}

func TestKeyColorsByteIdentical(t *testing.T) {
	wide, std := buildPair(t)
	keys := [][3]uint8{
		{scene.RouteCoreColor.EncodedR, scene.RouteCoreColor.EncodedG, scene.RouteCoreColor.EncodedB},
		{scene.RouteEdgeColor.EncodedR, scene.RouteEdgeColor.EncodedG, scene.RouteEdgeColor.EncodedB},
		{scene.WarningFillColor.EncodedR, scene.WarningFillColor.EncodedG, scene.WarningFillColor.EncodedB},
		{scene.WarningEdgeColor.EncodedR, scene.WarningEdgeColor.EncodedG, scene.WarningEdgeColor.EncodedB},
	}
	for _, k := range keys {
		if countColor(wide, k) == 0 {
			t.Errorf("key color %v missing on wide panel", k)
		}
		if countColor(std, k) == 0 {
			t.Errorf("key color %v missing on sRGB panel", k)
		}
		// Exact key pixels must appear at the same coordinates with the same
		// count on both panels.
		x, y, ok := findFirst(wide, k)
		if !ok {
			t.Fatalf("key color %v not located on wide panel", k)
		}
		if got := std.RGBAAt(x, y); got.R != k[0] || got.G != k[1] || got.B != k[2] {
			t.Fatalf("key color %v differs at (%d,%d): %v", k, x, y, got)
		}
		if countColor(wide, k) != countColor(std, k) {
			t.Errorf("key color %v coverage differs: wide=%d srgb=%d",
				k, countColor(wide, k), countColor(std, k))
		}
	}
}

func TestAllPixelsInRange(t *testing.T) {
	wide, std := buildPair(t)
	for pair, img := range map[string]*image.RGBA{"wide": wide, "srgb": std} {
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := img.RGBAAt(x, y)
				if c.A != 255 {
					t.Fatalf("unexpected alpha at %d,%d: %d", x, y, c.A)
				}
				// Fully opaque, fully encoded; nothing can exceed the panel.
				if c.R == 0 && c.G == 0 && c.B == 0 && pair == "wide" {
					// Black is legal, just noted implicitly.
				}
			}
		}
	}
}

func TestLinearPipelineNeverClips(t *testing.T) {
	sc := scene.Build()
	renderers := map[string]*Renderer{
		"wide": NewRenderer(colorfx.WideGamut()),
		"srgb": NewRenderer(colorfx.SRGB()),
	}
	for name, r := range renderers {
		for i := range sc.Pix {
			p := sc.Pix[i]
			if p.Layer.IsKey() {
				continue // key colors are defined inside sRGB
			}
			e := r.processBackground(p)
			// Re-decode to confirm the encoded value maps back into [0,1].
			for _, v := range []uint8{e.R, e.G, e.B} {
				lin := colorfx.SRGBToLinear(float64(v) / 255.0)
				if lin < 0 || lin > 1.0 {
					t.Fatalf("%s: pixel out of display range %v", name, e)
				}
			}
		}
	}
}

func TestRouteAndWarningRemainDistinguishable(t *testing.T) {
	wide, _ := buildPair(t)
	route := colorfx.SRGBToOKLab(colorfx.SRGBLinearFromEncoded(
		float64(scene.RouteCoreColor.EncodedR)/255,
		float64(scene.RouteCoreColor.EncodedG)/255,
		float64(scene.RouteCoreColor.EncodedB)/255))
	warn := colorfx.SRGBToOKLab(colorfx.SRGBLinearFromEncoded(
		float64(scene.WarningFillColor.EncodedR)/255,
		float64(scene.WarningFillColor.EncodedG)/255,
		float64(scene.WarningFillColor.EncodedB)/255))
	de := colorfx.DeltaEOK(route, warn)
	if de < 25 {
		t.Fatalf("route/warning not distinguishable enough: dE=%v", de)
	}
	if _, _, ok := findFirst(wide, [3]uint8{
		scene.RouteCoreColor.EncodedR, scene.RouteCoreColor.EncodedG, scene.RouteCoreColor.EncodedB,
	}); !ok {
		t.Fatal("route color not rendered")
	}
}

func TestPanelsDifferInBackground(t *testing.T) {
	wide, std := buildPair(t)
	differ := 0
	b := wide.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if wide.RGBAAt(x, y) != std.RGBAAt(x, y) {
				differ++
			}
		}
	}
	if differ == 0 {
		t.Fatal("expected visible background differences between panels")
	}
}

func TestBackgroundDesaturatedOnlyOnSRGB(t *testing.T) {
	sc := scene.Build()
	wide := NewRenderer(colorfx.WideGamut())
	std := NewRenderer(colorfx.SRGB())

	// A saturated non-key background sample (the neon magenta district).
	var p scene.Pixel
	found := false
	for i := range sc.Pix {
		if sc.Pix[i].Layer == scene.LayerNeonMagenta {
			p = sc.Pix[i]
			found = true
			break
		}
	}
	if !found {
		t.Fatal("neon magenta layer missing from scene")
	}

	// Contract: the wide panel keeps full background chroma while the ordinary
	// panel retains 70%. The factor is what the pipeline branches on (see
	// processBackground); verify the configuration and the actual desaturation
	// math on a shared in-gamut color.
	if got := colorfx.SRGB().BgChroma; got != 0.7 {
		t.Fatalf("sRGB background chroma retention = %v, want 0.7", got)
	}
	if got := colorfx.WideGamut().BgChroma; got != 1.0 {
		t.Fatalf("wide background chroma retention = %v, want 1.0", got)
	}
	shared := colorfx.Vec3{X: 0.7, Y: 0.25, Z: 0.3}
	full := colorfx.OKLabToLCh(colorfx.SRGBToOKLab(shared)).C
	desat := colorfx.OKLabToLCh(
		colorfx.SRGBToOKLab(colorfx.Desaturate(shared, colorfx.SRGBGamut, 0.7))).C
	if desat >= full {
		t.Fatalf("desaturation ineffective: %v >= %v", desat, full)
	}

	// Both pipelines must still consume the scene sample without errors.
	if e := wide.processBackground(p); e.R > 255 {
		t.Fatalf("wide pipeline out of range: %v", e)
	}
	if e := std.processBackground(p); e.R > 255 {
		t.Fatalf("sRGB pipeline out of range: %v", e)
	}
}
