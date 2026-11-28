package main

import (
	"math"
	"testing"
)

func TestHorizonStaysStraightUnderPan(t *testing.T) {
	src := BuildScene(640, 320)
	cam := Camera{
		Yaw:      3 * math.Pi / 180,
		Position: Vec3{X: 0.28},
	}
	h := measureHorizon(src, cam)
	if h.MaxDeviationPx > 0.01 {
		t.Fatalf("horizon deviation is %.4f px, want <= 0.01", h.MaxDeviationPx)
	}
}

func TestParallaxOrderingByDepth(t *testing.T) {
	src := BuildScene(640, 320)
	cam := Camera{
		Yaw:      3 * math.Pi / 180,
		Position: Vec3{X: 0.28},
	}
	far := imageShiftPixels(src, cam, -55, 0, skyDepth)
	mid := imageShiftPixels(src, cam, -55, 0, 18)
	near := imageShiftPixels(src, cam, -55, 0, 8.8)
	if !(near > mid && mid > far) {
		t.Fatalf("expected near > mid > far shifts, got near=%.3f mid=%.3f far=%.3f", near, mid, far)
	}
	if near-far < 2 {
		t.Fatalf("near/far relative displacement is only %.3f px", near-far)
	}
}

func TestForwardWarpCreatesAndFillsRealHoles(t *testing.T) {
	src := BuildScene(640, 320)
	cam := Camera{
		Yaw:      3 * math.Pi / 180,
		Position: Vec3{X: 0.28},
	}
	warped := WarpPanorama(src, cam)
	holes := AnalyzeHoles(warped.Valid, warped.W, warped.H)
	if holes.TotalPixels == 0 || holes.Components < 2 {
		t.Fatalf("expected disocclusion and margin holes, got %+v", holes)
	}
	filled := EdgeExtend(warped)
	if filled.Stats.RemainingPixels != 0 {
		t.Fatalf("fill left %d uncovered pixels", filled.Stats.RemainingPixels)
	}
	if filled.Stats.FilledPixels != holes.TotalPixels {
		t.Fatalf("filled %d pixels, holes were %d", filled.Stats.FilledPixels, holes.TotalPixels)
	}
	if filled.Stats.HorizontalPixels == 0 {
		t.Fatal("expected horizontal edge extension to handle the new right margin")
	}
}

func TestFarSidePreferredForDepthDiscontinuity(t *testing.T) {
	wr := &WarpResult{
		W: 8, H: 2,
		Pixels: make([]RGB, 16),
		Depth:  make([]float64, 16),
		Valid:  make([]bool, 16),
	}
	for y := 0; y < 2; y++ {
		i0 := y*8 + 0
		i1 := y*8 + 7
		wr.Valid[i0], wr.Valid[i1] = true, true
		wr.Pixels[i0], wr.Depth[i0] = RGB{180, 30, 20}, 8
		wr.Pixels[i1], wr.Depth[i1] = RGB{25, 80, 190}, 1000
	}
	filled := EdgeExtend(wr)
	if filled.Stats.BackgroundPreferred == 0 {
		t.Fatal("expected far-depth side to be preferred")
	}
	for x := 1; x < 7; x++ {
		c := filled.Pixels[x]
		if c.B != 190 || c.R != 25 {
			t.Fatalf("hole x=%d got %+v, want far background sample", x, c)
		}
	}
}

func TestOneSidedFillUsesEdgeStripNotSinglePixel(t *testing.T) {
	wr := &WarpResult{
		W: 12, H: 1,
		Pixels: make([]RGB, 12),
		Depth:  make([]float64, 12),
		Valid:  make([]bool, 12),
	}
	wr.Valid[0], wr.Valid[1] = true, true
	wr.Depth[0], wr.Depth[1] = 400, 400
	wr.Pixels[0], wr.Pixels[1] = RGB{200, 30, 20}, RGB{20, 180, 90}
	filled := EdgeExtend(wr)
	var hasRed, hasGreen bool
	for x := 2; x < 12; x++ {
		switch filled.Pixels[x] {
		case (RGB{200, 30, 20}):
			hasRed = true
		case (RGB{20, 180, 90}):
			hasGreen = true
		}
	}
	if !hasRed || !hasGreen {
		t.Fatalf("one-sided fill collapsed to a single edge sample: red=%v green=%v", hasRed, hasGreen)
	}
}

func TestHoleComponentAnalysis(t *testing.T) {
	valid := []bool{
		true, true, true, true,
		true, false, true, true,
		true, true, false, false,
	}
	stats := AnalyzeHoles(valid, 4, 3)
	if stats.TotalPixels != 3 || stats.Components != 2 || stats.Largest != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
