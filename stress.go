package main

import "math/rand"

// stressMaterials is a deliberately small palette so bucket reuse is common.
var stressMaterials = []Material{
	{R: 0.2, G: 0.2, B: 0.8, A: 1, Kind: 1},
	{R: 0.8, G: 0.2, B: 0.2, A: 1, Kind: 1},
	{R: 0.2, G: 0.8, B: 0.3, A: 1, Kind: 1},
	{R: 0.9, G: 0.8, B: 0.1, A: 0.3, Kind: 2},
	{R: 0.1, G: 0.7, B: 0.9, A: 0.5, Kind: 2},
	{R: 0.7, G: 0.2, B: 0.8, A: 0.7, Kind: 2},
}

// RandomScene builds a deterministic overlapping scene from seed.
func RandomScene(rng *rand.Rand, count int) *Scene {
	s := &Scene{}
	for i := 0; i < count; i++ {
		mat := stressMaterials[rng.Intn(len(stressMaterials))]
		shape := ShapeKind(rng.Intn(2))
		size := 30 + rng.Float64()*90
		o := &Object{
			Material: mat,
			Shape:    shape,
			P: [2]float64{
				rng.Float64() * imgW * 0.8,
				rng.Float64() * imgH * 0.8,
			},
			R: [2]float64{size, size * (0.5 + rng.Float64())},
			Z: rng.Float64()*10 - 2,
		}
		if shape == ShapeCircle {
			o.R[1] = 0
		}
		s.Add(o)
	}
	return s
}

// runStressChecks renders many random scenes on both paths, performs random
// single-instance material migrations, and reports the number of mismatches.
func runStressChecks() int {
	failed := 0
	for seed := int64(1); seed <= 40; seed++ {
		rng := rand.New(rand.NewSource(seed))
		scene := RandomScene(rng, 24)
		batcher := BatchAll(scene)

		if !Equal(RenderPerObject(scene, imgW, imgH),
			RenderBatched(batcher, imgW, imgH)) {
			failed++
			continue
		}

		// Migrate several random instances between materials and re-check.
		for step := 0; step < 6; step++ {
			o := scene.Objects()[rng.Intn(len(scene.Objects()))]
			mat := stressMaterials[rng.Intn(len(stressMaterials))]
			batcher.SetMaterial(o, mat)
			if !Equal(RenderPerObject(scene, imgW, imgH),
				RenderBatched(batcher, imgW, imgH)) {
				failed++
				break
			}
		}

		// Stable IDs must remain unique and unchanged after migrations.
		seen := make(map[uint64]bool)
		for _, o := range scene.Objects() {
			if seen[o.ID] {
				failed++
				break
			}
			seen[o.ID] = true
		}
	}
	return failed
}
