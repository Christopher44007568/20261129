package ldi

import (
	"image/color"
	"testing"
)

func TestEnclosedHoleFallbackCarriesSourceLayer(t *testing.T) {
	const size = 5
	res := &WarpResult{
		Width:  size,
		Height: size,
		Pixels: make([]PixelSource, size*size),
		Holes:  make([]HolePixel, size*size),
	}
	sourceColor := color.RGBA{R: 40, G: 90, B: 200, A: 255}
	for i := range res.Pixels {
		res.Pixels[i] = PixelSource{
			Color:       sourceColor,
			Depth:       42,
			SourceLayer: 2,
			SourceX:     10,
			SourceY:     10,
			Valid:       true,
		}
		res.Holes[i].SourceLayer = -1
	}
	center := res.Width*2 + 2
	res.Pixels[center] = PixelSource{}
	res.Holes[center] = HolePixel{SourceLayer: -1}

	exterior := findExterior(res)
	fillEnclosedHoles(res, 4, exterior)
	suppressSourceEdgeHoles(res, 20, 20)
	finishStats(res)

	got := res.Pixels[center]
	if !got.Valid || !got.Fallback {
		t.Fatalf("center pixel = %#v, want fallback fill", got)
	}
	if got.SourceLayer != 2 || got.Color != sourceColor || got.Depth != 42 {
		t.Fatalf("fallback provenance = %#v, want layer 2 color/depth", got)
	}
	hole := res.Holes[center]
	if hole.Class != HoleFallback || hole.SourceLayer != 2 {
		t.Fatalf("mask = %#v, want fallback from layer 2", hole)
	}
	if res.Stats.FallbackPixels != 1 || res.Stats.HoleLayerCounts[2] != 1 {
		t.Fatalf("stats = %#v, want one layer-2 fallback", res.Stats)
	}
}

func TestBorderConnectedGapIsNotFilled(t *testing.T) {
	const size = 5
	res := &WarpResult{
		Width:  size,
		Height: size,
		Pixels: make([]PixelSource, size*size),
		Holes:  make([]HolePixel, size*size),
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if x < 3 {
				continue
			}
			i := y*size + x
			res.Pixels[i] = PixelSource{
				Color:       color.RGBA{G: 200, A: 255},
				Depth:       30,
				SourceLayer: 0,
				SourceX:     x,
				SourceY:     y,
				Valid:       true,
			}
			res.Holes[i].SourceLayer = -1
		}
	}
	exterior := findExterior(res)
	fillEnclosedHoles(res, 10, exterior)
	res.Stats.ExteriorPixels = countTrue(exterior)
	finishStats(res)
	if res.Pixels[res.Width*2].Valid {
		t.Fatal("border-connected exterior was incorrectly filled")
	}
	if res.Stats.FallbackPixels != 0 || res.Stats.ExteriorPixels == 0 {
		t.Fatalf("stats = %#v, want exterior pixels and no fallback", res.Stats)
	}
}
