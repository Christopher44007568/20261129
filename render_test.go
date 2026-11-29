package main

import (
	"math"
	"testing"
)

func TestCellCentersAreUniqueAndOwnTheirSites(t *testing.T) {
	scene, err := buildScene(20261129)
	if err != nil {
		t.Fatal(err)
	}
	index := newCellGrid(scene.Cells)
	for i := range scene.Cells {
		if !scene.View.Inner.ContainsMargin(
			scene.Cells[i].Center.X, scene.Cells[i].Center.Y, 0.010,
		) {
			t.Fatalf("cell %d center is not inside the glass", i)
		}
		first, _, d1, _ := index.twoNearest(
			scene.Cells[i].Center.X, scene.Cells[i].Center.Y,
		)
		if first != i {
			t.Fatalf("cell %d center resolves to cell %d", i, first)
		}
		if d1 > 1e-9 {
			t.Fatalf("cell %d has a non-zero distance to its own center", i)
		}
	}

	for i := range scene.Cells {
		for j := i + 1; j < len(scene.Cells); j++ {
			dx := scene.Cells[i].Center.X - scene.Cells[j].Center.X
			dy := scene.Cells[i].Center.Y - scene.Cells[j].Center.Y
			if math.Hypot(dx, dy) <= 1e-9 {
				t.Fatalf("cells %d and %d share a center", i, j)
			}
		}
	}
}

func TestProjectionAttenuationIsBelowWindowEnergy(t *testing.T) {
	scene, err := buildScene(20261129)
	if err != nil {
		t.Fatal(err)
	}
	sourceMax := V3{}
	for _, trans := range scene.Layer.Transmit {
		sourceMax.X = math.Max(sourceMax.X, trans.X)
		sourceMax.Y = math.Max(sourceMax.Y, trans.Y)
		sourceMax.Z = math.Max(sourceMax.Z, trans.Z)
	}

	raw, _ := buildProjection(scene)
	soft := boxBlurV3(raw, 1, 2)
	halo := boxBlurV3(raw, 18, 3)
	for i := range raw {
		projected := soft[i].MulV(wallAlbedo).Mul(projectionGain)
		scatter := halo[i].MulV(wallAlbedo).Mul(projectionGain * projectionScatter)
		projected = projected.Add(scatter).Mul(wallExposure).Clamp01()
		for channel := 0; channel < 3; channel++ {
			if projected.channel(channel) > sourceMax.channel(channel)+1e-9 {
				t.Fatalf(
					"pixel %d channel %d projects %.5f above window energy %.5f",
					i, channel, projected.channel(channel), sourceMax.channel(channel),
				)
			}
		}
	}
}
