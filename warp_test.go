package ldi

import (
	"image/color"
	"testing"
)

func TestWarpZBufferKeepsForegroundOverBackground(t *testing.T) {
	srcCam := NewCamera(11, 11, 20)
	targetCam := srcCam
	l := NewLDI(11, 11)
	front := color.RGBA{R: 240, G: 20, B: 20, A: 255}
	back := color.RGBA{R: 20, G: 220, B: 20, A: 255}
	l.Pixels[l.Index(5, 5)] = []Layer{
		{Color: front, Depth: 10, SourceLayer: 0},
		{Color: back, Depth: 20, SourceLayer: 1},
	}

	cfg := DefaultWarpConfig()
	cfg.MaxFillRadius = 2
	got := WarpLDI(l, srcCam, targetCam, cfg).Pixel(5, 5)
	if !got.Valid {
		t.Fatal("center target pixel was not resolved")
	}
	if got.Color != front {
		t.Fatalf("center color = %#v, want foreground %#v", got.Color, front)
	}
	if got.Depth != 10 || got.SourceLayer != 0 {
		t.Fatalf("center source = depth %.1f layer %d, want depth 10 layer 0", got.Depth, got.SourceLayer)
	}
}

func TestWarpFillsDisocclusionFromHiddenSourceLayer(t *testing.T) {
	srcCam := NewCamera(80, 60, 80)
	targetCam := srcCam
	targetCam.Position.X = 5

	near := color.RGBA{R: 220, G: 30, B: 30, A: 255}
	far := color.RGBA{R: 25, G: 210, B: 90, A: 255}
	l := NewLDI(80, 60)
	for y := 0; y < 60; y++ {
		for x := 0; x < 80; x++ {
			background := Layer{Color: far, Depth: 50}
			if x >= 30 && x < 50 && y >= 10 && y < 50 {
				l.Pixels[l.Index(x, y)] = []Layer{
					{Color: near, Depth: 20, SourceLayer: 0},
					{Color: far, Depth: 50, SourceLayer: 1},
				}
			} else {
				l.Pixels[l.Index(x, y)] = []Layer{background}
			}
		}
	}

	cfg := DefaultWarpConfig()
	cfg.SplatRadius = 1
	cfg.MaxFillRadius = 4
	got := WarpLDI(l, srcCam, targetCam, cfg)

	if got.Stats.HiddenLayerPixels == 0 {
		t.Fatal("expected a disocclusion recovered from LDI layer 1")
	}
	found := false
	for y := 0; y < got.Height; y++ {
		for x := 0; x < got.Width; x++ {
			hole := got.Hole(x, y)
			if hole.Class != HoleSecondaryLayer {
				continue
			}
			found = true
			if hole.SourceLayer != 1 {
				t.Fatalf("hole at (%d,%d) source layer = %d, want 1", x, y, hole.SourceLayer)
			}
			pixel := got.Pixel(x, y)
			if pixel.SourceLayer != hole.SourceLayer {
				t.Fatalf("mask layer %d does not match pixel layer %d", hole.SourceLayer, pixel.SourceLayer)
			}
			if pixel.Color != far {
				t.Fatalf("hole color = %#v, want background %#v", pixel.Color, far)
			}
		}
	}
	if !found {
		t.Fatal("no secondary-layer hole pixels found")
	}

	nearPixel := got.Pixel(20, 30)
	if !nearPixel.Valid || nearPixel.Color != near || nearPixel.SourceLayer != 0 {
		t.Fatalf("foreground pixel = %#v, want near layer unwarped over background", nearPixel)
	}
}
