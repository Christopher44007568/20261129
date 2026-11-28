package main

import (
	"math"
	"testing"
)

func TestCrackFieldIsPeriodicAcrossSeam(t *testing.T) {
	profile := NewProfile()
	cracks := NewCrackNetwork(profile, 20261129)
	for _, y := range []float64{0.12, 0.55, 1.10, 1.68, 2.08} {
		for _, theta := range []float64{-2.9, -1.1, 0.4, 2.8} {
			a := cracks.Sample(theta-math.Pi, y)
			b := cracks.Sample(theta+math.Pi, y)
			if math.Abs(a.Depth-b.Depth) > 1e-10 {
				t.Fatalf("depth seam mismatch at theta=%g y=%g: %g != %g",
					theta, y, a.Depth, b.Depth)
			}
			if math.Abs(a.GradX-b.GradX) > 1e-9 || math.Abs(a.GradY-b.GradY) > 1e-9 {
				t.Fatalf("normal seam mismatch at theta=%g y=%g", theta, y)
			}
		}
	}
}

func TestCrackFieldStaysBounded(t *testing.T) {
	profile := NewProfile()
	cracks := NewCrackNetwork(profile, 20261129)
	for y := 0.02; y < profile.Height; y += 0.071 {
		for theta := -math.Pi; theta < math.Pi; theta += 0.093 {
			s := cracks.Sample(theta, y)
			if s.Depth < 0 || s.Depth > 1 {
				t.Fatalf("depth out of range at theta=%g y=%g: %g", theta, y, s.Depth)
			}
			if math.IsNaN(s.GradX) || math.IsNaN(s.GradY) || math.IsInf(s.GradX, 0) || math.IsInf(s.GradY, 0) {
				t.Fatalf("non-finite normal gradient at theta=%g y=%g", theta, y)
			}
		}
	}
}

func TestCrackWidthsVary(t *testing.T) {
	profile := NewProfile()
	cracks := NewCrackNetwork(profile, 20261129)
	minW, maxW, meanW := cracks.WidthStats()
	if maxW < minW*2.5 {
		t.Fatalf("crack widths lack variation: min=%g max=%g", minW, maxW)
	}
	if meanW <= 0 || meanW >= maxW {
		t.Fatalf("invalid mean crack width: %g", meanW)
	}
}

func TestProfileIsContinuous(t *testing.T) {
	p := NewProfile()
	for _, point := range p.Points[1 : len(p.Points)-1] {
		a := p.Radius(point.Y - 1e-7)
		b := p.Radius(point.Y + 1e-7)
		if math.Abs(a-b) > 1e-6 {
			t.Fatalf("profile discontinuity at y=%g: %g != %g", point.Y, a, b)
		}
	}
}
