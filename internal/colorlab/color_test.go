package colorlab

import (
	"math"
	"testing"
)

func TestOKLChRoundTrip(t *testing.T) {
	c := NewLCh(OKLCH, 0.62, 0.13, 38)
	lab := c.Oklab()
	lch := LCh{L: lab.L, C: math.Hypot(lab.A, lab.B), H: math.Atan2(lab.B, lab.A) * 180 / math.Pi}
	if lch.H < 0 {
		lch.H += 360
	}
	if math.Abs(lch.L-0.62) > 0.002 || math.Abs(lch.C-0.13) > 0.002 || math.Abs(lch.H-38) > 0.5 {
		t.Fatalf("round trip mismatch: %+v", lch)
	}
}

func TestCIELChRoundTrip(t *testing.T) {
	c := NewLCh(CIELCH, 55, 20, 210)
	lab := c.Lab()
	h := math.Atan2(lab.B, lab.A) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	if math.Abs(lab.L-55) > 0.02 || math.Abs(math.Hypot(lab.A, lab.B)-20) > 0.02 || math.Abs(h-210) > 0.2 {
		t.Fatalf("round trip mismatch: L=%.2f C=%.2f H=%.2f", lab.L, math.Hypot(lab.A, lab.B), h)
	}
}

func TestSpaceParser(t *testing.T) {
	for input, want := range map[string]Space{
		"oklch": OKLCH, "OKLAB": OKLCH, "lch": CIELCH, "CIELCH": CIELCH,
	} {
		got, err := ParseSpace(input)
		if err != nil || got != want {
			t.Errorf("ParseSpace(%q) = %q, %v", input, got, err)
		}
	}
	if _, err := ParseSpace("rgb"); err == nil {
		t.Error("expected an error for unsupported space")
	}
}
