package main

import (
	"math"
	"testing"
)

func TestBeerAttenuation(t *testing.T) {
	m := &Medium{IOR: 1.5, Sigma: Vec3{0.5, 0.2, 0.06}}
	got := Beer(m, Vec3{0, 0, -1}, 3.0, Vec3{})
	// Larger absorption coefficient means lower transmission. With
	// red absorbed most, blue survives, giving a cyan body colour.
	if !(got.Z > got.Y && got.Y > got.X) {
		t.Fatalf("expected B>G>R transmission, got %+v", got)
	}
	if math.Abs(got.Z-math.Exp(-0.06*3.0)) > 1e-9 {
		t.Fatal("beer law mismatch")
	}
}

func TestPleochroismChangesWithDirection(t *testing.T) {
	m := &Medium{
		Pleo: true,
		SigX: Vec3{0.15, 0.45, 0.85},
		SigY: Vec3{0.7, 0.48, 0.2},
		SigZ: Vec3{0.35, 0.7, 0.5},
	}
	alongX := m.Absorption(Vec3{1, 0, 0})
	alongY := m.Absorption(Vec3{0, 1, 0})
	if alongX == alongY {
		t.Fatal("pleochroic absorption must differ by axis")
	}
}
