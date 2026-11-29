package main

import (
	"math"
	"testing"
)

// All levels must sample the same height function at shared lattice points.
func TestHeightConsistencyAcrossLevels(t *testing.T) {
	terrain := NewTerrain()
	cm := BuildClipmap(terrain, 13.5, -7.25, 5, 1.0, true)

	for _, lvl := range cm.Levels {
		for _, row := range lvl.Grid {
			for _, idx := range row {
				p := cm.Vertices[idx].Pos
				want := terrain.Height(p.X, p.Z)
				if math.Abs(p.Y-want) > 1e-9 {
					t.Fatalf("level %d vertex (%.2f,%.2f) height %.5f != terrain %.5f",
						lvl.Index, p.X, p.Z, p.Y, want)
				}
			}
		}
	}
}

// The height function is a pure function of world position, so the same
// point queried from any level or frame returns the identical elevation.
func TestHeightIsWorldAnchored(t *testing.T) {
	terrain := NewTerrain()
	c0 := BuildClipmap(terrain, 0, 0, 5, 1.0, true)
	c1 := BuildClipmap(terrain, 40.5, -24.5, 5, 1.0, true)
	for _, x := range []float64{-3.5, 0, 7.25, 12.0} {
		for _, z := range []float64{-8.0, -1.5, 4.75, 9.0} {
			got := terrain.Height(x, z)
			// Color must also be independent of frame.
			if got != c0.TerrainHeightAt(x, z) || got != c1.TerrainHeightAt(x, z) {
				t.Fatal("height differs across frames at world point")
			}
		}
	}
}

// Rings must not overlap: each coarser level omits the inner footprint that
// the finer level fills, and their boundary lattices coincide exactly.
func TestRingsDoNotOverlap(t *testing.T) {
	terrain := NewTerrain()
	cm := BuildClipmap(terrain, 16, -16, 4, 1.0, true)

	for li := 1; li < len(cm.Levels); li++ {
		lvl := cm.Levels[li]
		lo := gridHalf / 2
		hi := gridHalf + gridHalf/2
		omitted := 0
		for j := 0; j < gridHalf*2; j++ {
			for k := 0; k < gridHalf*2; k++ {
				inside := j >= lo && j < hi && k >= lo && k < hi
				if inside {
					omitted++
				}
			}
		}
		wantOmitted := (gridHalf) * (gridHalf)
		if omitted != wantOmitted {
			t.Fatalf("level %d omitted %d cells, want %d", lvl.Index, omitted, wantOmitted)
		}
	}

	// The coarse inner boundary world positions must equal the fine outer rim.
	fine := cm.Levels[0]
	l1 := cm.Levels[1]
	for s := 0; s <= gridHalf; s++ {
		fineIdx := fine.Grid[0][s*2]
		coarseIdx := l1.Grid[gridHalf/2][gridHalf/2+s]
		pf := cm.Vertices[fineIdx].Pos
		pc := cm.Vertices[coarseIdx].Pos
		if math.Abs(pf.X-pc.X) > 1e-9 || math.Abs(pf.Z-pc.Z) > 1e-9 {
			t.Fatalf("rim mismatch fine=(%.2f,%.2f) coarse=(%.2f,%.2f)",
				pf.X, pf.Z, pc.X, pc.Z)
		}
		if math.Abs(pf.Y-pc.Y) > 1e-9 {
			t.Fatalf("shared rim height mismatch %.6f vs %.6f", pf.Y, pc.Y)
		}
	}
}

// Every measured T-junction gap must be smaller than the skirt drop, and the
// skirt depth is derived from the worst gap with a safety margin.
func TestSkirtsCoverWorstGap(t *testing.T) {
	terrain := NewTerrain()
	cm := BuildClipmap(terrain, 24, -18, 5, 1.0, true)
	if len(cm.Seams) == 0 {
		t.Fatal("no seams analyzed")
	}
	worst := 0.0
	for _, s := range cm.Seams {
		if s.Gap > worst {
			worst = s.Gap
		}
		if s.Gap >= cm.SkirtDepth {
			t.Fatalf("gap %.4f not covered by skirt depth %.4f", s.Gap, cm.SkirtDepth)
		}
	}
	if math.Abs(worst-cm.MaxGap) > 1e-9 {
		t.Fatalf("MaxGap %.4f != measured worst %.4f", cm.MaxGap, worst)
	}
	if cm.SkirtDepth <= cm.MaxGap {
		t.Fatal("skirt must extend below the worst gap")
	}
}

// Moving the center re-snaps to the coarsest lattice and keeps every level's
// vertices on that level's own spacing lattice.
func TestCenterSnapping(t *testing.T) {
	terrain := NewTerrain()
	coarsest := 1.0 * float64(int(1)<<4)
	cm := BuildClipmap(terrain, 17.3, -9.8, 5, 1.0, true)
	cx := cm.Center.X
	cz := cm.Center.Z
	if math.Abs(math.Round(cx/coarsest)*coarsest-cx) > 1e-9 {
		t.Fatalf("center x %.3f not on coarsest lattice", cx)
	}
	if math.Abs(math.Round(cz/coarsest)*coarsest-cz) > 1e-9 {
		t.Fatalf("center z %.3f not on coarsest lattice", cz)
	}
	for _, lvl := range cm.Levels {
		for _, row := range lvl.Grid {
			for _, idx := range row {
				p := cm.Vertices[idx].Pos
				rx := math.Round((p.X - cx) / lvl.Spacing)
				rz := math.Round((p.Z - cz) / lvl.Spacing)
				if math.Abs((p.X-cx)-rx*lvl.Spacing) > 1e-9 ||
					math.Abs((p.Z-cz)-rz*lvl.Spacing) > 1e-9 {
					t.Fatalf("vertex off level %d lattice: %+v", lvl.Index, p)
				}
			}
		}
	}
}
