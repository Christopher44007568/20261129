package main

import (
	"math"
	"testing"
)

func TestInclusionCentresStayInside(t *testing.T) {
	gem := BrilliantCut(Air)
	// Every inclusion centre must lie strictly inside every half-space.
	for _, c := range []Vec3{
		{0, 0, 0}, {0.2, 0.05, 0.1}, {-0.2, 0, 0.1},
		{0.15, 0.1, 0.15}, {0, -0.2, 0},
	} {
		for _, pl := range gem.Planes {
			if pl.Normal.Dot(c) > pl.Offset+1e-6 {
				t.Fatalf("inclusion centre %+v outside plane %+v", c, pl)
			}
		}
	}
}

func TestBubbleActualExtent(t *testing.T) {
	bubble := &Medium{Name: "gas", IOR: 1.0}
	el := &Ellipsoid{
		Center:   Vec3{0, 0, 0},
		Radius:   Vec3{0.08, 0.08, 0.08},
		Interior: bubble,
	}
	r := Ray{Origin: Vec3{0, 0, 5}, Dir: Vec3{0, 0, -1}}
	var h Hit
	if !el.Intersect(r, &h) {
		t.Fatal("no hit")
	}
	// A radius-0.08 sphere centred at origin is first reached at z=0.08.
	if math.Abs(h.Point.Z-0.08) > 1e-6 {
		t.Fatalf("bubble must be hit near z=0.08, got %+v", h.Point)
	}
}
