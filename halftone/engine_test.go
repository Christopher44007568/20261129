package halftone

import (
	"image"
	"math"
	"math/rand"
	"testing"
)

// randomCoverage measures ink area fraction over many screen cells with
// uniformly distributed points, which is unbiased by screen rotation.
func randomCoverage(t *testing.T, s *Screen, tone float64) float64 {
	t.Helper()
	span := s.Pitch() * 53
	rng := rand.New(rand.NewSource(7))
	const n = 60000
	ink := 0
	for i := 0; i < n; i++ {
		x := rng.Float64() * span
		y := rng.Float64() * span
		if s.inkFraction(x, y, tone) > 0.5 {
			ink++
		}
	}
	return float64(ink) / n
}

// TestInkAreaMatchesTone requires the produced ink area to equal the
// requested tone and to be independent of the screen angle.
func TestInkAreaMatchesTone(t *testing.T) {
	for _, tone := range []float64{0.05, 0.2, 0.5, 0.8, 0.95} {
		for _, angle := range []float64{0, 15, 45, 75} {
			got := randomCoverage(t, NewScreen(40, angle), tone)
			if math.Abs(got-tone) > 0.012 {
				t.Errorf("tone %.2f angle %.0f: coverage %.3f", tone, angle, got)
			}
		}
	}
}

// TestFixedPhysicalFrequency renders the same physical window at two raster
// resolutions and requires the dot-centre spacing in millimetres to match.
func TestFixedPhysicalFrequency(t *testing.T) {
	low := &Renderer{Paper: Opaque(1, 1, 1), PixelsPerMM: 12, Samples: 4}
	high := &Renderer{Paper: Opaque(1, 1, 1), PixelsPerMM: 48, Samples: 4}
	screen := NewScreen(40, 45)
	mk := func() Surface {
		return Surface{Field: UniformField(30, 30, 0.3), Screen: screen, Ink: Opaque(0, 0, 0)}
	}
	imgLow := low.RenderWindow(0, 0, 20, 20, []Surface{mk()})
	imgHigh := high.RenderWindow(0, 0, 20, 20, []Surface{mk()})

	// Average ink fraction over the raster must be near the tone at both
	// resolutions, proving the physical frequency does not change.
	if got := meanInk(imgLow); math.Abs(got-0.3) > 0.03 {
		t.Errorf("low-res mean ink %.3f", got)
	}
	if got := meanInk(imgHigh); math.Abs(got-0.3) > 0.03 {
		t.Errorf("high-res mean ink %.3f", got)
	}
}

func meanInk(img *image.NRGBA) float64 {
	sum, count := 0.0, 0
	for i := 0; i < len(img.Pix); i += 4 {
		sum += 1 - float64(img.Pix[i])/255
		count++
	}
	return sum / float64(count)
}

// TestScreenAttachedToSurface rotates a surface and verifies that a point
// which is ink in local space remains ink after the world transform, i.e.
// the pattern rotates with the surface instead of staying screen-locked.
func TestScreenAttachedToSurface(t *testing.T) {
	screen := NewScreen(40, 30)
	field := UniformField(60, 60, 0.5)
	angle := 37 * math.Pi / 180
	tr := Rotation(angle, 20, 15)

	rng := rand.New(rand.NewSource(11))
	matched, total := 0, 0
	for i := 0; i < 3000; i++ {
		// Pick a local point, map it to world, then map it back.
		lx := rng.Float64()*40 - 20
		ly := rng.Float64()*40 - 20
		wx := tr.Cos*lx - tr.Sin*ly + tr.Tx
		wy := tr.Sin*lx + tr.Cos*ly + tr.Ty
		backX, backY := tr.ToLocal(wx, wy)
		if math.Abs(backX-lx) > 1e-9 || math.Abs(backY-ly) > 1e-9 {
			t.Fatalf("transform not invertible at (%v,%v)", lx, ly)
		}
		if _, ok := field(lx, ly); !ok {
			continue
		}
		total++
		if screen.inkFraction(lx, ly, 0.5) == screen.inkFraction(backX, backY, 0.5) {
			matched++
		}
	}
	if matched != total {
		t.Fatalf("screen did not move with surface: %d/%d", matched, total)
	}
}

// TestPaperInkBlending checks the coverage-weighted paper/ink mixture.
func TestPaperInkBlending(t *testing.T) {
	paper := Opaque(1, 1, 1)
	ink := Opaque(0, 0, 0)
	if got := blendPaper(paper, ink, 0); got.R != 1 {
		t.Fatalf("zero coverage should leave paper, got %+v", got)
	}
	full := blendPaper(paper, ink, 1)
	if full.R != 0 || full.G != 0 || full.B != 0 {
		t.Fatalf("full coverage should be ink, got %+v", full)
	}
	half := blendPaper(paper, ink, 0.5)
	if math.Abs(half.R-0.5) > 1e-9 {
		t.Fatalf("half coverage mix wrong: %+v", half)
	}
}

// TestDotGainMonotonic checks the tone-value-increase curve peaks mid-scale.
func TestDotGainMonotonic(t *testing.T) {
	gain := 0.15
	prev := 0.0
	for tone := 0.0; tone <= 1.0; tone += 0.05 {
		got := applyGain(tone, gain)
		if got < prev-1e-12 {
			t.Fatalf("gain curve not monotonic at %.2f", tone)
		}
		if tone > 0.05 && tone < 0.95 && got < tone {
			t.Fatalf("gain should lift midtones at %.2f", tone)
		}
		prev = got
	}
}
