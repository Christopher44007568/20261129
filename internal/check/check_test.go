package check

import (
	"math"
	"testing"

	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
)

func sampleMesh() *mesh.Mesh {
	return &mesh.Mesh{
		Name:       "sample",
		HasAlpha:   true,
		ColorSpace: colorspace.SRGB,
		Vertices: []mesh.Vertex{
			{X: 0, R: 0.2, G: 0.4, B: 0.6, A: 1.0},                       // 0 healthy
			{X: 1, R: 1.7, G: 0.4, B: 0.6, A: 1.0},                       // 1 range
			{X: 2, R: 0.2, G: -0.1, B: 0.6, A: 1.0},                      // 2 range
			{X: 3, R: 0.2, G: 0.4, B: 0.6, A: -0.2},                      // 3 alpha
			{X: 4, R: 0.2, G: 0.4, B: 0.6, A: 1.4},                       // 4 alpha
			{X: 5, R: math.NaN(), G: 0.4, B: math.Inf(1), A: math.NaN()}, // 5 all
			{X: 6, R: 1.5, G: 0.4, B: 0.6, A: 0.4},                       // 6 range + valid transparency
		},
		Faces: [][3]int{{0, 1, 2}, {2, 3, 4}},
	}
}

func TestRangeAndAlphaDetection(t *testing.T) {
	rep := Analyze(sampleMesh(), colorspace.Unknown)

	if rep.IsTarget(0) {
		t.Fatal("healthy vertex 0 must not be a target")
	}
	for _, idx := range []int{1, 2, 3, 4, 5} {
		if !rep.IsTarget(idx) {
			t.Errorf("vertex %d must be flagged", idx)
		}
	}
	if rep.Counts[Range] != 4 {
		t.Errorf("range count = %d, want 4", rep.Counts[Range])
	}
	if rep.Counts[Alpha] != 3 {
		t.Errorf("alpha count = %d, want 3", rep.Counts[Alpha])
	}
	if rep.Counts[ColorSpace] != 0 {
		t.Errorf("colorspace count = %d, want 0 with valid header", rep.Counts[ColorSpace])
	}

	if got := rep.CorrectedVertex(1).R; got != 1 {
		t.Errorf("over-range R = %v, want clamped 1", got)
	}
	if got := rep.CorrectedVertex(2).G; got != 0 {
		t.Errorf("negative G = %v, want clamped 0", got)
	}
	if got := rep.CorrectedVertex(3).A; got != 0 {
		t.Errorf("negative alpha = %v, want 0", got)
	}
	if got := rep.CorrectedVertex(4).A; got != 1 {
		t.Errorf("over-range alpha = %v, want 1", got)
	}
	v5 := rep.CorrectedVertex(5)
	if v5.R != 0 || v5.B != 1 || v5.A != 1 {
		t.Errorf("non-finite fix = %+v, want R=0 B=1 A=1", v5)
	}
}

func TestCorrectionOnlyTouchesTargets(t *testing.T) {
	m := sampleMesh()
	rep := Analyze(m, colorspace.Unknown)

	for i, want := range m.Vertices {
		got := rep.CorrectedVertex(i)
		if rep.IsTarget(i) {
			continue
		}
		if got != want {
			t.Errorf("healthy vertex %d changed: got %+v want %+v", i, got, want)
		}
	}
}

func TestMissingDeclarationFlagsAllVertices(t *testing.T) {
	m := sampleMesh()
	m.ColorSpace = colorspace.Unknown
	m.Declared = ""
	rep := Analyze(m, colorspace.Unknown)

	if !rep.DeclarationMissing || rep.Assumed != colorspace.SRGB {
		t.Fatalf("missing declaration not handled: %+v", rep)
	}
	if rep.Counts[ColorSpace] != len(m.Vertices) {
		t.Errorf("colorspace count = %d, want %d",
			rep.Counts[ColorSpace], len(m.Vertices))
	}
}

func TestMislabeledDeclaration(t *testing.T) {
	m := sampleMesh() // header says sRGB
	rep := Analyze(m, colorspace.Linear)

	if !rep.Mislabeled || rep.Assumed != colorspace.Linear {
		t.Fatalf("mislabel not detected: %+v", rep)
	}
	if rep.Counts[ColorSpace] != len(m.Vertices) {
		t.Errorf("colorspace count = %d, want %d",
			rep.Counts[ColorSpace], len(m.Vertices))
	}
}

func TestTransparentVertexGetsBlendedColor(t *testing.T) {
	rep := Analyze(sampleMesh(), colorspace.Unknown)
	var found bool
	for _, is := range rep.Issues {
		if is.Vertex == 6 {
			found = true
			if is.BlendedNRGBA[3] == 0 || is.BlendedNRGBA[3] == 255 {
				t.Errorf("blended alpha byte = %d, want intermediate", is.BlendedNRGBA[3])
			}
			if hex := BlendedHex(is.BlendedNRGBA); len(hex) != 9 || hex[0] != '#' {
				t.Errorf("blended hex = %q", hex)
			}
		}
	}
	if !found {
		t.Fatal("vertex 6 issue missing")
	}
}

func TestImplicitAlphaIsNotAnomaly(t *testing.T) {
	m := sampleMesh()
	m.HasAlpha = false
	rep := Analyze(m, colorspace.Unknown)
	if rep.Counts[Alpha] != 0 {
		t.Errorf("implicit alpha flagged: %d", rep.Counts[Alpha])
	}
}

func TestAllTransparentVerticesReportBlend(t *testing.T) {
	m := sampleMesh()
	// Add a perfectly healthy transparent vertex.
	m.Vertices = append(m.Vertices, mesh.Vertex{X: 7, R: 0.3, G: 0.5, B: 0.7, A: 0.25})
	rep := Analyze(m, colorspace.Unknown)

	var healthyBlend bool
	for _, is := range rep.Transparent {
		if is.Vertex == len(m.Vertices)-1 {
			healthyBlend = true
			if is.BlendedNRGBA[3] == 0 || is.BlendedNRGBA[3] == 255 {
				t.Errorf("blended alpha byte = %d", is.BlendedNRGBA[3])
			}
		}
	}
	if !healthyBlend {
		t.Fatal("healthy transparent vertex missing from Transparent list")
	}
	if rep.IsTarget(len(m.Vertices) - 1) {
		t.Fatal("healthy transparent vertex must not be a correction target")
	}
}
