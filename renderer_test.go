package main

import (
	"math/rand"
	"testing"
)

func TestDemoPathsProduceIdenticalOutput(t *testing.T) {
	scene := BuildDemo()
	ref := RenderPerObject(scene, 80, 60)
	batched := RenderBatched(BatchAll(scene), 80, 60)
	if !Equal(ref, batched) {
		_, n := DiffImage(ref, batched)
		t.Fatalf("paths differ on %d pixels", n)
	}
}

func TestStableIDsNeverChange(t *testing.T) {
	scene := BuildDemo()
	want := make(map[uint64]bool)
	for _, o := range scene.Objects() {
		want[o.ID] = true
	}

	batcher := BatchAll(scene)
	for _, o := range scene.Objects() {
		batcher.SetMaterial(o, stressMaterials[int(o.ID)%len(stressMaterials)])
	}

	got := 0
	for _, key := range batcher.order {
		for _, o := range batcher.batches[key].objects {
			if !want[o.ID] {
				t.Fatalf("unexpected new ID %d", o.ID)
			}
			got++
		}
	}
	if got != len(want) {
		t.Fatalf("object count changed: got %d want %d", got, len(want))
	}
}

func TestMigrationMovesOnlyOneInstance(t *testing.T) {
	scene := BuildDemo()
	batcher := BatchAll(scene)
	target := scene.Find(2)
	old := target.Material

	oldIDs := append([]uint64(nil), batcher.IDsFor(old)...)
	batcher.SetMaterial(target, matGlassB)

	if containsID(batcher.IDsFor(old), target.ID) {
		t.Fatal("target remains in old bucket")
	}
	if !containsID(batcher.IDsFor(matGlassB), target.ID) {
		t.Fatal("target absent from new bucket")
	}
	for _, id := range oldIDs {
		if id == target.ID {
			continue
		}
		if !containsID(batcher.IDsFor(old), id) {
			t.Fatalf("unrelated instance %d moved out of old bucket", id)
		}
	}
}

func TestNearOpaqueOccludesFarTransparent(t *testing.T) {
	scene := &Scene{}
	glass := Material{R: 0, G: 1, B: 0, A: 0.4}
	wall := Material{R: 0.1, G: 0.1, B: 0.1, A: 1}
	scene.Add(&Object{Material: glass, Shape: ShapeRect,
		P: [2]float64{0, 0}, R: [2]float64{10, 10}, Z: 8})
	scene.Add(&Object{Material: wall, Shape: ShapeRect,
		P: [2]float64{0, 0}, R: [2]float64{10, 10}, Z: 1})

	ref := RenderPerObject(scene, 10, 10)
	batched := RenderBatched(BatchAll(scene), 10, 10)
	if !Equal(ref, batched) {
		t.Fatal("paths differ")
	}
	c := ref.color[0]
	if c != [4]float64{wall.R, wall.G, wall.B, 1} {
		t.Fatalf("near opaque wall was blended: %v", c)
	}
}

func TestAlphaOrderIndependentOfSubmission(t *testing.T) {
	build := func(reverse bool) *Scene {
		objs := []*Object{
			{Material: Material{R: 1, G: 0, B: 0, A: 0.5},
				Shape: ShapeRect, P: [2]float64{0, 0}, R: [2]float64{8, 8}, Z: 3},
			{Material: Material{R: 0, G: 1, B: 0, A: 0.5},
				Shape: ShapeRect, P: [2]float64{0, 0}, R: [2]float64{8, 8}, Z: 2},
			{Material: Material{R: 0, G: 0, B: 1, A: 0.5},
				Shape: ShapeRect, P: [2]float64{0, 0}, R: [2]float64{8, 8}, Z: 1},
		}
		if reverse {
			for i, j := 0, len(objs)-1; i < j; i, j = i+1, j-1 {
				objs[i], objs[j] = objs[j], objs[i]
			}
		}
		s := &Scene{}
		for _, o := range objs {
			s.Add(o)
		}
		return s
	}

	a := RenderPerObject(build(false), 8, 8)
	b := RenderPerObject(build(true), 8, 8)
	if !Equal(a, b) {
		t.Fatal("alpha result depends on submission order")
	}

	// Manual expectation: blue (nearest) over green over red over background.
	bg := [4]float64{Background.R, Background.G, Background.B, 1}
	red := blend(bg, Material{R: 1, G: 0, B: 0, A: 0.5})
	green := blend(red, Material{R: 0, G: 1, B: 0, A: 0.5})
	want := blend(green, Material{R: 0, G: 0, B: 1, A: 0.5})
	if a.color[0] != want {
		t.Fatalf("blend order wrong: got %v want %v", a.color[0], want)
	}
}

func blend(dst [4]float64, m Material) [4]float64 {
	return [4]float64{
		m.R*m.A + dst[0]*(1-m.A),
		m.G*m.A + dst[1]*(1-m.A),
		m.B*m.A + dst[2]*(1-m.A),
		1,
	}
}

func TestRandomScenesMatch(t *testing.T) {
	for seed := int64(100); seed < 130; seed++ {
		rng := rand.New(rand.NewSource(seed))
		scene := RandomScene(rng, 20)
		ref := RenderPerObject(scene, 96, 72)
		batched := RenderBatched(BatchAll(scene), 96, 72)
		if !Equal(ref, batched) {
			_, n := DiffImage(ref, batched)
			t.Fatalf("seed %d differs on %d pixels", seed, n)
		}
	}
}
