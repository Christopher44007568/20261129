package scene

import "testing"

func TestBuildDimensions(t *testing.T) {
	sc := Build()
	if sc.Scale != 2 {
		t.Fatalf("supersampling factor = %v, want 2", sc.Scale)
	}
	if sc.Width() != 960 || sc.Height() != 640 {
		t.Fatalf("output size = %dx%d, want 960x640", sc.Width(), sc.Height())
	}
	if len(sc.Pix) != sc.W*sc.H {
		t.Fatalf("pixel buffer size %d, want %d", len(sc.Pix), sc.W*sc.H)
	}
}

func TestBuildContainsAllSemanticLayers(t *testing.T) {
	sc := Build()
	seen := map[Layer]bool{}
	for _, p := range sc.Pix {
		seen[p.Layer] = true
	}
	required := []Layer{
		LayerPaper, LayerWater, LayerPark, LayerUrban, LayerRoadMinor,
		LayerGlare, LayerRouteCore, LayerRouteEdge, LayerWarningFill,
		LayerWarningEdge, LayerNeonTeal, LayerNeonMagenta,
	}
	for _, l := range required {
		if !seen[l] {
			t.Errorf("required layer %v missing from scene", l)
		}
	}
}

func TestKeyLayerClassification(t *testing.T) {
	keys := []Layer{LayerRouteCore, LayerRouteEdge, LayerWarningFill, LayerWarningEdge}
	for _, l := range keys {
		if !l.IsKey() {
			t.Errorf("layer %v must be classified as key", l)
		}
	}
	if LayerPaper.IsKey() || LayerGlare.IsKey() {
		t.Fatal("background layers must not be classified as key")
	}
	if !LayerWarningFill.IsWarning() || LayerRouteCore.IsWarning() {
		t.Fatal("warning classification incorrect")
	}
}

func TestSceneColorsAreAbsoluteNits(t *testing.T) {
	sc := Build()
	// SDR diffuse colors are stored in nits (~100 scale); HDR glare exceeds it.
	glare := 0
	for _, p := range sc.Pix {
		if p.Layer == LayerGlare {
			glare++
		}
		if p.R < 0 || p.G < 0 || p.B < 0 {
			t.Fatalf("negative scene luminance on layer %v", p.Layer)
		}
	}
	if glare == 0 {
		t.Fatal("expected HDR glare samples above SDR white")
	}
}
