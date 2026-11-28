package palette

import (
	"fmt"
	"math"
	"testing"

	"routepalette/internal/colorlab"
)

func TestPaletteRetainsVisualSeparators(t *testing.T) {
	for _, space := range []colorlab.Space{colorlab.OKLCH, colorlab.CIELCH} {
		p := New(space)
		if err := p.Validate(); err != nil {
			t.Fatalf("%s: %v", space, err)
		}
		if len(p.Categories) != 4 {
			t.Fatalf("%s: got %d categories", space, len(p.Categories))
		}
		if p.MinDeltaLStar() < 12 {
			t.Errorf("%s: minimum L* gap is %.1f", space, p.MinDeltaLStar())
		}
		if p.MinGrayContrast() < 1.4 {
			t.Errorf("%s: grayscale categories are too close: %.2f", space, p.MinGrayContrast())
		}
		for _, kind := range []colorlab.CVD{colorlab.Protanopia, colorlab.Deuteranopia, colorlab.Tritanopia} {
			if got := p.MinDeltaE(kind); got < 18 {
				t.Errorf("%s: %s minimum Lab distance is %.1f", space, kind, got)
			}
		}
		if !widthsIncrease(p) {
			t.Errorf("%s: line widths do not increase with luminance", space)
		}
		if !symbolsAreUnique(p) {
			t.Errorf("%s: station symbols are not unique", space)
		}
		if !patternsAreUnique(p) {
			t.Errorf("%s: line patterns are not unique", space)
		}
		if !luminanceIncreases(p) {
			t.Errorf("%s: luminance is not an increasing ladder", space)
		}
	}
}

func TestSimulationRestoresLuminance(t *testing.T) {
	p := New(colorlab.OKLCH)
	for _, kind := range []colorlab.CVD{colorlab.Protanopia, colorlab.Deuteranopia, colorlab.Tritanopia, colorlab.Grayscale} {
		for _, cat := range p.Categories {
			want := cat.Color.Luminance()
			got := colorlab.Simulate(cat.Color, kind).Luminance()
			if math.Abs(got-want) > 0.002 {
				t.Errorf("%s/%s luminance %.4f -> %.4f", kind, cat.ID, want, got)
			}
		}
	}
}

func widthsIncrease(p Palette) bool {
	for i := 1; i < len(p.Categories); i++ {
		if p.Categories[i].Width <= p.Categories[i-1].Width {
			return false
		}
	}
	return true
}

func symbolsAreUnique(p Palette) bool {
	seen := map[Symbol]bool{}
	for _, cat := range p.Categories {
		if seen[cat.Symbol] {
			return false
		}
		seen[cat.Symbol] = true
	}
	return true
}

func patternsAreUnique(p Palette) bool {
	seen := map[string]bool{}
	for _, cat := range p.Categories {
		key := fmt.Sprint(cat.Pattern)
		if seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func luminanceIncreases(p Palette) bool {
	for i := 1; i < len(p.Categories); i++ {
		if p.Categories[i].Color.Luminance() <= p.Categories[i-1].Color.Luminance() {
			return false
		}
	}
	return true
}
