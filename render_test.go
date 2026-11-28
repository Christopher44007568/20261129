package main

import (
	"math"
	"testing"
)

func testCausticConfig() CausticConfig {
	return CausticConfig{
		Resolution:     72,
		SurfaceSamples: 180,
		FieldRadius:    1.70,
		FloorRadius:    1.04,
		Depth:          2.45,
		WaterIOR:       1.333,
	}
}

func TestHeightFieldIsFixed(t *testing.T) {
	field := NewHeightField()
	for i := -20; i <= 20; i++ {
		for j := -20; j <= 20; j++ {
			x := float64(i) * 0.083
			z := float64(j) * 0.077
			h1, h2 := field.At(x, z), field.At(x, z)
			if h1 != h2 {
				t.Fatalf("height at (%g,%g) changed: %g != %g", x, z, h1, h2)
			}
			if math.IsNaN(h1) || math.IsInf(h1, 0) {
				t.Fatalf("non-finite height at (%g,%g)", x, z)
			}
		}
	}
}

func TestCausticAccumulationIsDeterministic(t *testing.T) {
	field := NewHeightField()
	cfg := testCausticConfig()
	a := AccumulateCaustics(field, lightStudy[0], cfg)
	b := AccumulateCaustics(field, lightStudy[0], cfg)
	if a.Mean != b.Mean || a.Max != b.Max || len(a.Values) != len(b.Values) {
		t.Fatal("caustic statistics changed between identical renders")
	}
	for i := range a.Values {
		if a.Values[i] != b.Values[i] {
			t.Fatalf("caustic sample %d changed between identical renders", i)
		}
	}
}

func TestLightDirectionChangesCaustics(t *testing.T) {
	field := NewHeightField()
	cfg := testCausticConfig()
	a := AccumulateCaustics(field, lightStudy[0], cfg)
	b := AccumulateCaustics(field, lightStudy[1], cfg)
	diff := 0.0
	for i := range a.Values {
		diff += math.Abs(a.Values[i]/a.Mean - b.Values[i]/b.Mean)
	}
	diff /= float64(len(a.Values))
	if diff < 0.05 {
		t.Fatalf("moving the light barely changed the caustic map: mean diff %.4f", diff)
	}
}

func TestCrestRayIntersectsSurface(t *testing.T) {
	field := NewHeightField()
	origin := Vec3{0, 2.15, 3.35}
	target := Vec3{0, -0.02, 0}
	dir := target.Sub(origin).Normalize()
	p, n, distance, ok := traceHeightfield(field, origin, dir)
	if !ok {
		t.Fatal("central camera ray missed the fixed surface")
	}
	if math.Abs(p.Y-field.At(p.X, p.Z)) > 2e-5 {
		t.Fatalf("intersection is off the surface by %g", math.Abs(p.Y-field.At(p.X, p.Z)))
	}
	if distance <= 0 || math.Abs(n.Length()-1) > 1e-9 {
		t.Fatal("invalid hit distance or normal")
	}
}
