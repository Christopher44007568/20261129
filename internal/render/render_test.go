package render

import (
	"image/png"
	"io"
	"testing"

	"routepalette/internal/colorlab"
	"routepalette/internal/palette"
)

func TestSheetRendersAllViews(t *testing.T) {
	for _, space := range []colorlab.Space{colorlab.OKLCH, colorlab.CIELCH} {
		img, err := Sheet(palette.New(space))
		if err != nil {
			t.Fatalf("%s: %v", space, err)
		}
		if got := img.Bounds().Dx(); got != sheetW {
			t.Errorf("%s: width %d", space, got)
		}
		if got := img.Bounds().Dy(); got != sheetH {
			t.Errorf("%s: height %d", space, got)
		}
		colors := map[uint32]bool{}
		for y := 0; y < sheetH; y += 11 {
			for x := 0; x < sheetW; x += 11 {
				i := img.PixOffset(x, y)
				if img.Pix[i+3] != 255 {
					t.Fatalf("%s: transparent pixel at %d,%d", space, x, y)
				}
				key := uint32(img.Pix[i])<<16 | uint32(img.Pix[i+1])<<8 | uint32(img.Pix[i+2])
				colors[key] = true
			}
		}
		if len(colors) < 100 {
			t.Errorf("%s: rendered image appears empty (%d colors)", space, len(colors))
		}
	}
}

func TestSheetEncodesPNG(t *testing.T) {
	img, err := Sheet(palette.New(colorlab.OKLCH))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(io.Discard, img); err != nil {
		t.Fatal(err)
	}
}

func TestPatternCoverage(t *testing.T) {
	if got := patternCoverage(123, nil); got != 1 {
		t.Errorf("solid pattern = %v", got)
	}
	p := []float64{10, 10}
	for _, tt := range []struct {
		s    float64
		want float64
	}{{0, 1}, {5, 1}, {10, 0}, {15, 0}, {20, 1}} {
		if got := patternCoverage(tt.s, p); got != tt.want {
			t.Errorf("patternCoverage(%v) = %v, want %v", tt.s, got, tt.want)
		}
	}
}
