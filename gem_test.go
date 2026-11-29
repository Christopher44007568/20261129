package main

import (
	"math"
	"testing"
)

func TestBrilliantCutIsConvex(t *testing.T) {
	gem := BrilliantCut(Air)
	// Every vertex of every defining ring must satisfy all half-spaces.
	const k = 8
	rings := []Ring{
		{Y: 0.36, R: 0.45},
		{Y: 0.24, R: 1.0},
		{Y: -0.04, R: 1.0},
		{Y: -0.42, R: 0.62},
		{Y: -0.72, R: 0.12},
	}
	for _, rg := range rings {
		for i := 0; i < k; i++ {
			a := 2 * math.Pi * float64(i) / k
			p := Vec3{rg.R * math.Cos(a), rg.Y, rg.R * math.Sin(a)}
			for _, pl := range gem.Planes {
				if d := pl.Normal.Dot(p) - pl.Offset; d > 1e-9 {
					t.Fatalf("vertex %+v outside plane %+v by %v", p, pl, d)
				}
			}
		}
	}
}

func TestRayEntersAndExits(t *testing.T) {
	gem := BrilliantCut(Air)
	r := Ray{Origin: Vec3{0, 0, 4}, Dir: Vec3{0, 0, -1}}
	var h Hit
	if !gem.Intersect(r, &h) {
		t.Fatal("expected entry hit")
	}
	entry := h.T
	inside := r.At(entry + 0.01)
	r2 := Ray{Origin: inside, Dir: r.Dir}
	var h2 Hit
	if !gem.Intersect(r2, &h2) {
		t.Fatal("expected exit hit from interior")
	}
	exit := inside.Add(r.Dir.Scale(h2.T))
	if exit.Z > 0 {
		t.Fatalf("exit point still inside-looking: %+v", exit)
	}
}

func TestRefractionAndTIR(t *testing.T) {
	incident := Vec3{0, 0, -1}
	n := Vec3{0, 0, 1}
	dir, ok := refract(incident, n, 1.0/1.5)
	if !ok || math.Abs(dir.Z+1) > 1e-9 {
		t.Fatalf("normal-incidence refraction wrong: %+v", dir)
	}
	grazing := Vec3{0.99, 0, -0.14107}.Norm()
	if _, ok := refract(grazing, n, 1.74/1.0); ok {
		t.Fatal("expected total internal reflection at grazing angle")
	}
}
