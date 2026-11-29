package main

import (
	"math"
	"testing"
)

func TestEllipsoidEntryExit(t *testing.T) {
	inner := &Medium{Name: "inner", IOR: 1.3}
	el := &Ellipsoid{
		Center: Vec3{0, 0, 0}, Radius: Vec3{1, 2, 1}, Spin: 0.5, Interior: inner,
	}
	r := Ray{Origin: Vec3{0, 0, 5}, Dir: Vec3{0, 0, -1}}
	var h Hit
	if !el.Intersect(r, &h) {
		t.Fatal("expected entry hit")
	}
	if math.Abs(h.Point.Z-1) > 1e-6 {
		t.Fatalf("entry at z=%v want 1", h.Point.Z)
	}
	if h.Normal.Dot(r.Dir) >= 0 {
		t.Fatal("entry normal should oppose ray")
	}
	// Continue from inside; the next hit must be the far side.
	inside := Ray{Origin: r.At(h.T + 0.01), Dir: r.Dir}
	var h2 Hit
	if !el.Intersect(inside, &h2) {
		t.Fatal("expected exit hit")
	}
	if h2.Point.Z > -0.9 {
		t.Fatalf("exit too close: %+v", h2.Point)
	}
}
