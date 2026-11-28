package main

import (
	"math"
	"testing"
)

func TestSampleCellUsesAreaAverage(t *testing.T) {
	src := newSurface(8, 4)
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			i := (y*src.w + x) * 3
			v := 0.0
			if x >= 4 {
				v = 1
			}
			src.pix[i], src.pix[i+1], src.pix[i+2] = v, v, v
		}
	}
	stats := sampleCell(src, 0, 0, 1, 1)
	if math.Abs(stats.color.R-0.5) > 0.001 ||
		math.Abs(stats.color.G-0.5) > 0.001 ||
		math.Abs(stats.color.B-0.5) > 0.001 {
		t.Fatalf("area average = %#v, want 0.5 grey", stats.color)
	}
}

func TestMipChainIsDeduplicatedAndBounded(t *testing.T) {
	src := newSurface(256, 144)
	src.fillBackground(cNight, cDeep)
	levels := buildMipChain(src)
	if len(levels) < 4 {
		t.Fatalf("got %d mip levels, want at least 4", len(levels))
	}
	for i := 1; i < len(levels); i++ {
		if levels[i].w >= levels[i-1].w || levels[i].h >= levels[i-1].h {
			t.Fatalf("mip %d is not smaller than mip %d", i, i-1)
		}
	}
}

func TestThinPlatformEdgeSurvivesSmallGrid(t *testing.T) {
	src := newSurface(180, 100)
	src.fillBackground(cNavy, cNavy)
	src.strokeSegment(0, 43, 180, 43, 1, cBone, 1, maskEdge)

	for _, size := range []struct{ w, h int }{{24, 14}, {36, 20}, {60, 34}} {
		frame := pixelate(src, size.w, size.h)
		bone := 0
		for _, index := range frame.index {
			if int(index) == paletteBone {
				bone++
			}
		}
		if bone < size.w/3 {
			t.Fatalf("%dx%d edge retention: got %d bone pixels, want at least %d",
				size.w, size.h, bone, size.w/3)
		}
	}
}

func TestCharacterAndOutlineSurviveDownsample(t *testing.T) {
	src := newSurface(160, 96)
	src.fillBackground(cTeal, cTeal)
	src.fillRect(44, 22, 116, 76, cNavy, 1, maskCharacter)
	src.fillRect(44, 22, 116, 76, cNavy, 0, maskCharacterFill)
	src.fillRect(44, 22, 116, 27, cInk, 1, maskOutline)
	src.fillRect(44, 71, 116, 76, cInk, 1, maskOutline)
	src.fillRect(44, 22, 49, 76, cInk, 1, maskOutline)
	src.fillRect(111, 22, 116, 76, cInk, 1, maskOutline)

	frame := pixelate(src, 32, 20)
	ink, character := 0, 0
	for _, index := range frame.index {
		switch int(index) {
		case paletteInk:
			ink++
		case paletteNight, palettePlum, paletteCrimson, paletteCoral, paletteMauve, paletteRose:
			character++
		}
	}
	if ink < 8 {
		t.Fatalf("outline retention: got %d ink pixels, want at least 8", ink)
	}
	if character == 0 {
		t.Fatal("character fill disappeared entirely")
	}
}

func TestPaletteIsClosedAndNoisePassProtectsSemantics(t *testing.T) {
	frame := &pixelFrame{
		w:     3,
		h:     3,
		index: make([]uint8, 9),
		cover: make([]float32, 9),
	}
	for i := range frame.index {
		frame.index[i] = paletteTeal
	}
	frame.index[4] = paletteCoral
	frame.cover[4] = 1
	removeIsolatedNoise(frame)
	if frame.index[4] != paletteCoral {
		t.Fatal("isolated-pixel pass changed a protected semantic cell")
	}
	for _, index := range frame.index {
		if int(index) >= len(palette) {
			t.Fatalf("palette index %d outside the %d-colour palette", index, len(palette))
		}
	}
}

func TestMagnifyUsesHardCellBlocks(t *testing.T) {
	frame := &pixelFrame{
		w: 2, h: 2,
		index: []uint8{paletteInk, paletteCoral, paletteCream, paletteTeal},
	}
	img := magnify(frame, 4)
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			want := frame.colorAt(x/4, y/4)
			i := img.PixOffset(x, y)
			got := RGB{
				R: float64(img.Pix[i]) / 255,
				G: float64(img.Pix[i+1]) / 255,
				B: float64(img.Pix[i+2]) / 255,
			}
			if colorDistance(got, want) > 0.0001 {
				t.Fatalf("magnified pixel (%d,%d) = %#v, want %#v", x, y, got, want)
			}
		}
	}
}
