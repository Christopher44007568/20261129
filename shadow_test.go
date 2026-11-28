package main

import (
	"math"
	"testing"
)

func TestShadowLODSwitchesBeforeViewLOD(t *testing.T) {
	th := frameThresholds()
	if got, want := selectLOD(30, th.View), 1; got != want {
		t.Fatalf("view LOD at 30 = %d, want %d", got, want)
	}
	if got, want := selectLOD(30, th.Shadow), 2; got != want {
		t.Fatalf("shadow LOD at 30 = %d, want %d", got, want)
	}
	if got, want := selectLOD(50, th.View), 2; got != want {
		t.Fatalf("view LOD at 50 = %d, want %d", got, want)
	}
	if got, want := selectLOD(50, th.Shadow), 3; got != want {
		t.Fatalf("shadow LOD at 50 = %d, want %d", got, want)
	}
}

func TestAllShadowRootsStayOnTerrain(t *testing.T) {
	objects, _ := buildScene(20261129)
	th := frameThresholds()
	planFrame(objects, newCamera(1, 1), th, true)
	batches := collectShadowCasters(objects, true)
	for _, batch := range batches {
		gap := casterRootGap(batch)
		if math.Abs(gap) > 1e-6 {
			t.Errorf("%s root gap %.9f", batch.Name, gap)
		}
		terrain := TerrainHeight(batch.Anchor.X, batch.Anchor.Z)
		if math.Abs(terrain-batch.Anchor.Y) > 1e-6 {
			t.Errorf("%s anchor offset %.9f", batch.Name, terrain-batch.Anchor.Y)
		}
	}
}

func TestDappleCardsKeepLargeVoids(t *testing.T) {
	const minVoid = 0.28
	for seed := 1; seed <= 256; seed++ {
		ratio := DappleVoidRatio(seed*97+4, 96)
		if ratio < minVoid {
			t.Fatalf("seed %d void ratio %.4f below %.4f", seed, ratio, minVoid)
		}
	}
}

func TestSeparateShadowLODCutsTriangles(t *testing.T) {
	objects, _ := buildScene(20261129)
	th := frameThresholds()
	planFrame(objects, newCamera(1, 1), th, false)
	before := collectShadowCasters(objects, false)
	planFrame(objects, newCamera(1, 1), th, true)
	after := collectShadowCasters(objects, true)
	beforeTris, afterTris := 0, 0
	for _, b := range before {
		beforeTris += len(b.Tris)
	}
	for _, b := range after {
		afterTris += len(b.Tris)
	}
	if afterTris >= beforeTris {
		t.Fatalf("shadow triangles did not drop: %d -> %d", beforeTris, afterTris)
	}
	if reduction := float64(beforeTris-afterTris) / float64(beforeTris); reduction < 0.50 {
		t.Fatalf("shadow triangle reduction %.1f%% < 50%%", reduction*100)
	}
}

func TestShadowAlphaTestActuallyDiscards(t *testing.T) {
	objects, _ := buildScene(20261129)
	th := frameThresholds()
	planFrame(objects, newCamera(1, 1), th, true)
	batches := collectShadowCasters(objects, true)
	_, stats := renderShadowMap(batches, 96)
	if stats.AlphaDiscard == 0 {
		t.Fatal("shadow pass discarded no transparent foliage fragments")
	}
	if stats.FragmentsDraw == 0 {
		t.Fatal("shadow pass wrote no opaque fragments")
	}
}
