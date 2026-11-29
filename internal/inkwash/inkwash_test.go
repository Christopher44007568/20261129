package inkwash

import (
	"math"
	"testing"
)

func TestPermeateCannotLeaveMask(t *testing.T) {
	const w, h = 48, 40
	mask := newField(w, h)
	ink := newField(w, h)
	for y := 10; y < 31; y++ {
		for x := 8; x < 39; x++ {
			mask.set(x, y, 1)
			ink.set(x, y, 1)
		}
	}
	got := permeate(ink, mask, 12)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if mask.at(x, y) == 0 && got.at(x, y) != 0 {
				t.Fatalf("ink crossed occlusion boundary at (%d,%d): %v", x, y, got.at(x, y))
			}
		}
	}
	if got.at(20, 20) <= 0 {
		t.Fatal("expected diffused ink inside the mask")
	}
}

func TestPreparedLayerKeepsMaskBoundary(t *testing.T) {
	const w, h = 64, 48
	mask := newField(w, h)
	ink := newField(w, h)
	for y := 12; y < 36; y++ {
		for x := 16; x < 48; x++ {
			mask.set(x, y, 1)
			ink.set(x, y, 0.8)
		}
	}
	l := defaultLayer("test", mask, ink, 0.7)
	l.seed = 7
	l.edgeStrength = 0.8
	l.edgeWidth = 2
	l.wetness = 1
	l.prepare()
	for i := range l.ink.p {
		if l.mask.p[i] == 0 && l.ink.p[i] != 0 {
			t.Fatalf("prepared ink leaked at field index %d", i)
		}
	}
}

func TestDepthMakesNearInkDarker(t *testing.T) {
	far := depthPigment(0.05)
	near := depthPigment(0.95)
	farLum := 0.2126*far[0] + 0.7152*far[1] + 0.0722*far[2]
	nearLum := 0.2126*near[0] + 0.7152*near[1] + 0.0722*near[2]
	if nearLum >= farLum {
		t.Fatalf("near pigment should be darker: far=%f near=%f", farLum, nearLum)
	}
}

func TestDistantMountainKeepsRidgeInk(t *testing.T) {
	const w, h = 120, 80
	l := makeMountain(w, h, 0x2718, 0.08, float64(h)*0.70, 0.12, 4, []peak{
		{float64(w) * 0.52, 0, 22, 26, 1.2},
	})
	l.prepare()
	maxInk := float32(0)
	peakInk := float32(0)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := l.ink.at(x, y)
			if v > maxInk {
				maxInk = v
			}
			if x >= w/2-3 && x <= w/2+3 && y < h/2 {
				if v > peakInk {
					peakInk = v
				}
			}
		}
	}
	if peakInk < 0.08 || maxInk < 0.12 {
		t.Fatalf("distant ridge lost its ink line: peak=%f max=%f", peakInk, maxInk)
	}
}

func TestAllScenesRenderPaperAndInk(t *testing.T) {
	for _, name := range SceneNames() {
		img, err := RenderScene(name, 192, 120)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if img.Bounds().Dx() != 192 || img.Bounds().Dy() != 120 {
			t.Fatalf("%s: unexpected bounds %v", name, img.Bounds())
		}
		corner := img.NRGBAAt(8, 8)
		if corner.R < 230 || corner.A != 255 {
			t.Fatalf("%s: top-left should stay open paper, got %v", name, corner)
		}
		dark, sum := 0, 0.0
		for y := 0; y < 120; y++ {
			for x := 0; x < 192; x++ {
				c := img.NRGBAAt(x, y)
				lum := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
				sum += lum
				if lum < 100 {
					dark++
				}
			}
		}
		if dark < 40 {
			t.Fatalf("%s: expected visible near-ink, dark pixels=%d", name, dark)
		}
		if mean := sum / float64(192*120); math.IsNaN(mean) || mean < 140 {
			t.Fatalf("%s: image is too muddy, mean luminance=%f", name, mean)
		}
	}
}
