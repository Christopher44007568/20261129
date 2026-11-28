package main

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func noiseImage(w, h int, alpha func(x, y int) uint8) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x*37 + y*11) % 256),
				G: uint8((x*13 + y*53) % 256),
				B: uint8((x*x + y*y) % 256),
				A: alpha(x, y),
			})
		}
	}
	return img
}

func TestPow2(t *testing.T) {
	for _, n := range []int{1, 2, 4, 256, 1024} {
		if !isPow2(n) {
			t.Fatalf("%d should be pow2", n)
		}
	}
	for _, n := range []int{0, 3, 100, 255, 1000} {
		if isPow2(n) {
			t.Fatalf("%d should not be pow2", n)
		}
	}
}

func TestMipChainLen(t *testing.T) {
	cases := []struct{ w, h, want int }{
		{256, 256, 9}, {512, 128, 10}, {1, 1, 1}, {100, 100, 7}, {1000, 3, 10},
	}
	for _, c := range cases {
		if got := fullMipChainLen(c.w, c.h); got != c.want {
			t.Fatalf("fullMipChainLen(%d,%d)=%d want %d", c.w, c.h, got, c.want)
		}
	}
}

// Auto-generated mips must leave the base level pixel-identical.
func TestBaseLevelUntouched(t *testing.T) {
	base := noiseImage(64, 64, func(x, y int) uint8 { return uint8((x + y) % 256) })
	snapshot := make([]uint8, len(base.Pix))
	copy(snapshot, base.Pix)
	levels := buildMipChain(base)
	if !bytes.Equal(snapshot, base.Pix) {
		t.Fatal("base level pixels were modified by mip generation")
	}
	if levels[0] != image.Image(base) {
		t.Fatal("level 0 must be the original image, not a resample")
	}
	if len(levels) != 7 {
		t.Fatalf("64x64 chain = %d levels, want 7", len(levels))
	}
	last := levels[len(levels)-1].Bounds()
	if last.Dx() != 1 || last.Dy() != 1 {
		t.Fatalf("chain must terminate at 1x1, got %v", last)
	}
}

func TestNPOTChainTerminates(t *testing.T) {
	base := noiseImage(100, 37, func(x, y int) uint8 { return 255 })
	levels := buildMipChain(base)
	last := levels[len(levels)-1].Bounds()
	if last.Dx() != 1 || last.Dy() != 1 {
		t.Fatalf("NPOT chain must terminate at 1x1, got %dx%d", last.Dx(), last.Dy())
	}
	if len(levels) != fullMipChainLen(100, 37) {
		t.Fatalf("got %d levels, want %d", len(levels), fullMipChainLen(100, 37))
	}
}

func TestAlphaChecks(t *testing.T) {
	opaque := noiseImage(8, 8, func(x, y int) uint8 { return 255 })
	rep := &TextureReport{}
	checkAlpha(rep, opaque)
	if rep.Findings[0].Severity != SevWarn {
		t.Fatalf("uniform-255 alpha should warn, got %+v", rep.Findings[0])
	}

	invisible := noiseImage(8, 8, func(x, y int) uint8 { return 0 })
	rep = &TextureReport{}
	checkAlpha(rep, invisible)
	if rep.Findings[0].Severity != SevErr {
		t.Fatalf("all-zero alpha should error, got %+v", rep.Findings[0])
	}

	used := noiseImage(8, 8, func(x, y int) uint8 { return uint8(x * 30) })
	rep = &TextureReport{}
	checkAlpha(rep, used)
	if rep.Findings[0].Severity != SevInfo {
		t.Fatalf("used alpha should be info, got %+v", rep.Findings[0])
	}
}

func TestColorSpaceSniffPNG(t *testing.T) {
	// Minimal PNG signature + sRGB chunk + IEND.
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	buf.Write([]byte{0, 0, 0, 1}) // length
	buf.WriteString("sRGB")
	buf.Write([]byte{0, 0, 0, 0, 0}) // payload + crc (not validated)
	raw := buf.Bytes()[8:]           // sniffPNG is entered after the signature
	if got := sniffPNG(bytes.NewReader(raw)); got != spaceSRGB {
		t.Fatalf("sRGB chunk should yield srgb, got %v", got)
	}
}

func TestNormalMapMustBeLinear(t *testing.T) {
	rep := &TextureReport{}
	checkColorSpace(rep, "rock_n.png", spaceSRGB)
	if rep.Findings[0].Severity != SevErr {
		t.Fatalf("sRGB normal map should error, got %+v", rep.Findings[0])
	}
}
