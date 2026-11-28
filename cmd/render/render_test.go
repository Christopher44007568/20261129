package main

import (
	"image"
	"image/color"
	"testing"
)

func TestContrastRatio(t *testing.T) {
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	got := ContrastRatio(black, white)
	if got < 20.9 || got > 21.1 {
		t.Fatalf("black/white contrast = %.2f, want ~21", got)
	}
	if ContrastRatio(black, black) != 1 {
		t.Fatal("identical colors must have contrast 1")
	}
}

func TestBetterContrastColor(t *testing.T) {
	bg := color.RGBA{R: 250, G: 250, B: 250, A: 255}
	got := BetterContrastColor(bg,
		color.RGBA{R: 255, G: 255, B: 255, A: 255},
		color.RGBA{R: 0, G: 0, B: 0, A: 255})
	if got.R != 0 || got.G != 0 || got.B != 0 {
		t.Fatalf("expected black ink on light bg, got %+v", got)
	}
}

func TestDilateAndSubtract(t *testing.T) {
	mask := &Mask{Alpha: make([]uint8, 5*5), W: 5, H: 5}
	mask.Alpha[2*5+2] = 255

	dilated := Dilate(mask, 1)
	if CountCoverage(dilated) <= CountCoverage(mask) {
		t.Fatal("dilation must grow coverage")
	}
	outline := SubtractMask(dilated, mask)
	if outline.Alpha[2*5+2] != 0 {
		t.Fatal("subtracted outline must exclude the original fill")
	}
	if CountCoverage(outline) == 0 {
		t.Fatal("outline must contain pixels")
	}
}

func TestRoundedRectMask(t *testing.T) {
	rect := image.Rect(0, 0, 40, 20)
	mask := RoundedRectMask(rect, 8, 2)
	if mask.Alpha[0] != 0 {
		t.Fatal("corner pixel must be transparent")
	}
	if mask.Alpha[10*40+20] != 255 {
		t.Fatal("interior pixel must be fully opaque")
	}
}

func TestTextSizeAndMask(t *testing.T) {
	lines := []string{"AB", "01"}
	mask := RenderTextMask(lines, 2, 2)
	if mask.W <= 0 || mask.H <= 0 {
		t.Fatalf("non-empty mask expected, got %dx%d", mask.W, mask.H)
	}
	if CountCoverage(mask) == 0 {
		t.Fatal("rendered text must cover some pixels")
	}
}
