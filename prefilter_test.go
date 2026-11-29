package main

import (
	"math"
	"testing"
)

func TestSolidAnglePartition(t *testing.T) {
	im := newEnvImage(64, 32)
	sum := 0.0
	for y := 0; y < im.H; y++ {
		sum += 64 * im.TexelSolidAngle(0, y)
	}
	if math.Abs(sum-4*math.Pi) > 1e-10 {
		t.Fatalf("solid angle sum = %.12f, want 4pi", sum)
	}
}

func TestRoughnessMapping(t *testing.T) {
	cases := []float64{0.25, 0.5, 0.9}
	for _, r := range cases {
		if got, want := roughnessToAlpha(r), r*r; math.Abs(got-want) > 1e-15 {
			t.Fatalf("alpha(%v) = %v, want %v", r, got, want)
		}
	}
	if roughnessToAlpha(0) <= 0 {
		t.Fatal("zero roughness must use a nonzero alpha guard")
	}
}

func TestMipEnergyAndDirectionalPeak(t *testing.T) {
	src := buildEnvironment(64, 32)
	chain := buildMipChain(src, 7, 192)
	for _, m := range chain.Levels {
		rel := math.Abs(m.MeanLum-chain.SourceLm) / chain.SourceLm
		if rel > 1e-9 {
			t.Fatalf("mip %d energy error %.3g", m.Level, rel)
		}
	}
	last := chain.Levels[len(chain.Levels)-1]
	if last.W != 1 || last.H != 1 || math.Abs(last.MeanLum-chain.SourceLm) > 1e-12 {
		t.Fatalf("max mip is not the canonical average: %#v", last)
	}
	if chain.Levels[1].PeakLum <= chain.Levels[3].PeakLum {
		t.Fatalf("low-roughness peak %.3f is not sharper than level 3 peak %.3f",
			chain.Levels[1].PeakLum, chain.Levels[3].PeakLum)
	}
}
