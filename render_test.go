package main

import (
	"image/color"
	"testing"
)

func TestDepthMappingsAreMonotonic(t *testing.T) {
	enc := encFull
	prevR, prevOl, prevV := 1e9, 1e9, 1e9
	for i := 0; i <= 10; i++ {
		z := float64(i) / 10
		r := depthRadius(z, enc)
		ol := depthOutline(z, enc)
		c := fillColor(z, enc)
		v := value(c)
		if r > prevR || ol > prevOl || v > prevV {
			t.Fatalf("z=%.1f: encoding not decreasing with depth (r=%.2f ol=%.2f v=%.2f)", z, r, ol, v)
		}
		prevR, prevOl, prevV = r, ol, v
	}
}

func TestHueRunsWarmToCool(t *testing.T) {
	near := fillColor(0, encFull)
	far := fillColor(1, encFull)
	if near.R <= near.B {
		t.Fatalf("near object should be warm (R>B), got %+v", near)
	}
	if far.B <= far.R {
		t.Fatalf("far object should be cool (B>R), got %+v", far)
	}
}

func TestNoColorRenderIsGrayscale(t *testing.T) {
	img := Render(scene, encNoColor, 300, 200)
	for y := 0; y < img.Bounds().Dy(); y += 7 {
		for x := 0; x < img.Bounds().Dx(); x += 7 {
			r, g, b, _ := img.At(x, y).RGBA()
			if r != g || g != b {
				t.Fatalf("pixel (%d,%d) not gray: %d,%d,%d", x, y, r>>8, g>>8, b>>8)
			}
		}
	}
}

func TestNoColorStillSeparatesDepth(t *testing.T) {
	// Without color, near objects must be larger and thicker-outlined than far ones.
	if depthRadius(0, encNoColor) <= depthRadius(1, encNoColor) {
		t.Fatal("size encoding missing in no-color mode")
	}
	if depthOutline(0, encNoColor) <= depthOutline(1, encNoColor) {
		t.Fatal("outline encoding missing in no-color mode")
	}
}

// value is the HSV value channel: max(R,G,B). The luminance encoding lowers
// it monotonically with depth.
func value(c color.RGBA) float64 {
	m := float64(c.R)
	if float64(c.G) > m {
		m = float64(c.G)
	}
	if float64(c.B) > m {
		m = float64(c.B)
	}
	return m
}
