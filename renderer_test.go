package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestFoliageVerticesStayAboveTerrain(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	tris := buildFoliage(rng)
	clampFoliageToTerrain(tris)
	for i, tri := range tris {
		for _, v := range []vertex{tri.a, tri.b, tri.c} {
			floor := terrainHeight(v.pos.X, v.pos.Z)
			if v.pos.Y+1e-9 < floor {
				t.Fatalf("triangle %d vertex below terrain: y=%.6f floor=%.6f", i, v.pos.Y, floor)
			}
		}
	}
}

func TestViewClippingKeepsDepthInRange(t *testing.T) {
	cam := newCamera(Vec3{0, 0, 0}, Vec3{0, 0, 1}, Vec3{0, 1, 0}, 50, 0.1, 20, 1.5)
	tri := makeTriangle(
		vertex{pos: Vec3{-1, -1, -1}, norm: Vec3{0, 0, 1}},
		vertex{pos: Vec3{1, -1, 1}, norm: Vec3{0, 0, 1}},
		vertex{pos: Vec3{0, 1, 1}, norm: Vec3{0, 0, 1}},
		matBroadLeaf,
	)
	poly := cam.clipTriangle(tri)
	if len(poly) < 3 {
		t.Fatal("triangle crossing the near plane was discarded")
	}
	for _, v := range poly {
		if v.cam.Z < cam.Near-1e-9 || v.cam.Z > cam.Far+1e-9 {
			t.Fatalf("clipped vertex has camera depth %.6f", v.cam.Z)
		}
	}
}

func centeredTestCard() []triangle {
	n := Vec3{0, 0, 1}
	pts := []cardPoint{
		{center: Vec3{0, 0.5, 0}, width: 0.5, normal: n, uvV: 0, tint: Vec3{0.3, 0.5, 0.1}},
		{center: Vec3{0, 1.0, 0}, width: 0.5, normal: n, uvV: 1, tint: Vec3{0.3, 0.5, 0.1}},
	}
	return buildCardStrip(pts, Vec3{1, 0, 0}, matBroadLeaf)
}

func renderedSamples(tris []triangle, pos Vec3) int {
	cam := newCamera(pos, Vec3{0, 0.75, 0}, Vec3{0, 1, 0}, 45, 0.02, 20, 1)
	r := newRenderer(80, 80, 1, cam, tris)
	r.rasterize()
	n := 0
	for _, z := range r.depth {
		if !math.IsInf(z, 1) {
			n++
		}
	}
	return n
}

func TestSingleCardRendersFromBothSides(t *testing.T) {
	card := centeredTestCard()
	if len(card) != 2 {
		t.Fatalf("one quad strip segment should produce 2 triangles, got %d", len(card))
	}
	front := renderedSamples(card, Vec3{0, 0.75, 4})
	back := renderedSamples(card, Vec3{0, 0.75, -4})
	if front == 0 || back == 0 {
		t.Fatalf("double-sided card missing from a side: front=%d back=%d", front, back)
	}
	if front != back {
		t.Fatalf("single card should have equal coverage from opposite sides: front=%d back=%d", front, back)
	}
}

func TestBentNormalFacesViewer(t *testing.T) {
	normal := Vec3{0, 0, 1}
	view := Vec3{1, 0, 0.15}.Norm()
	bent := bendFoliageNormal(normal, view)
	if bent.Dot(view) <= normal.Dot(view) {
		t.Fatal("normal bending did not turn the normal toward the viewer")
	}
	flipped := bendFoliageNormal(normal.Mul(-1), view)
	if flipped.Dot(view) <= 0 {
		t.Fatal("back-facing normal was not flipped")
	}
}
