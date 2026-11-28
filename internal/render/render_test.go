package render

import (
	"image"
	"testing"

	"vcolorcheck/internal/check"
	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
)

func quadMesh() *mesh.Mesh {
	m := &mesh.Mesh{
		Name:       "quad",
		HasAlpha:   true,
		ColorSpace: colorspace.SRGB,
		Vertices: []mesh.Vertex{
			{X: -0.5, Y: -0.5, R: 0.9, G: 0.2, B: 0.2, A: 1},
			{X: 0.5, Y: -0.5, R: 0.9, G: 0.2, B: 0.2, A: 1},
			{X: 0.5, Y: 0.5, R: 0.9, G: 0.2, B: 0.2, A: 1},
			{X: -0.5, Y: 0.5, R: 0.9, G: 0.2, B: 0.2, A: 1},
		},
		Faces: [][3]int{{0, 1, 2}, {0, 2, 3}},
	}
	return m
}

func TestRenderProducesAllModes(t *testing.T) {
	m := quadMesh()
	rep := check.Analyze(m, colorspace.Unknown)
	for _, mode := range []Mode{Raw, Corrected, Highlight} {
		img := Render(m, rep, mode, 64, 64)
		if img.Bounds() != image.Rect(0, 0, 64, 64) {
			t.Fatalf("mode %d: bounds %v", mode, img.Bounds())
		}
		if !hasNonCheckerPixel(img) {
			t.Errorf("mode %d: mesh not visible", mode)
		}
	}
}

func TestRawIsBrighterThanCorrectedForSRGB(t *testing.T) {
	m := quadMesh()
	rep := check.Analyze(m, colorspace.Unknown)
	raw := Render(m, rep, Raw, 64, 64)
	corr := Render(m, rep, Corrected, 64, 64)

	var rawSum, corrSum float64
	var n int
	b := raw.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r1, g1, bl1, _ := raw.At(x, y).RGBA()
			r2, g2, bl2, _ := corr.At(x, y).RGBA()
			rawSum += float64(r1 + g1 + bl1)
			corrSum += float64(r2 + g2 + bl2)
			n++
		}
	}
	if rawSum <= corrSum {
		t.Errorf("raw preview not brighter: raw=%.0f corrected=%.0f", rawSum, corrSum)
	}
}

func TestTransparentMeshRevealsChecker(t *testing.T) {
	m := quadMesh()
	for i := range m.Vertices {
		m.Vertices[i].A = 0.4
	}
	rep := check.Analyze(m, colorspace.Unknown)
	img := Render(m, rep, Corrected, 64, 64)

	// Sample two interior pixels that must land on different checker
	// squares; with alpha < 1 both retain their distinct backdrops.
	c1 := img.NRGBAAt(20, 20)
	c2 := img.NRGBAAt(40, 40)
	if c1 == c2 {
		t.Fatalf("checker fully obscured: %v", c1)
	}
}

func TestHighlightMarksTargetVertices(t *testing.T) {
	m := quadMesh()
	m.Vertices[0].R = 1.8 // range anomaly at one corner
	rep := check.Analyze(m, colorspace.Unknown)
	img := Render(m, rep, Highlight, 64, 64)

	bounds := img.Bounds()
	var redPixels int
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			if c.R == MarkerRange.R && c.G == MarkerRange.G && c.B == MarkerRange.B {
				redPixels++
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("no range marker rendered")
	}
}

func hasNonCheckerPixel(img *image.NRGBA) bool {
	light := checkerColor(0, 0)
	dark := checkerColor(checkerSqPx, 0)
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			if c != light && c != dark {
				return true
			}
		}
	}
	return false
}
