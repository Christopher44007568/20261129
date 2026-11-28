package obj

import (
	"math"
	"sort"
)

type uvEdgeKey struct {
	A, B int
}

func makeUVEdgeKey(a, b int) uvEdgeKey {
	if a > b {
		a, b = b, a
	}
	return uvEdgeKey{A: a, B: b}
}

type unionFind struct {
	parent []int
}

func newUnionFind(n int) *unionFind {
	u := &unionFind{parent: make([]int, n)}
	for i := range u.parent {
		u.parent[i] = i
	}
	return u
}

func (u *unionFind) find(x int) int {
	for u.parent[x] != x {
		u.parent[x] = u.parent[u.parent[x]]
		x = u.parent[x]
	}
	return x
}

func (u *unionFind) union(a, b int) {
	ra, rb := u.find(a), u.find(b)
	if ra != rb {
		u.parent[rb] = ra
	}
}

// correctUV detects texture charts whose triangles disagree on handedness.
// Mirrored charts are intentionally legal: their negative (clockwise) UV area
// is preserved. Only outlier triangles inside an otherwise coherent chart are
// repaired, by exchanging two UV corners.
func (a *Audit) correctUV(work []workTriangle) {
	uf := newUnionFind(len(work))
	edges := make(map[uvEdgeKey][]int)
	hasUV := make([]bool, len(work))
	for i := range work {
		t := &work[i]
		if !a.triangleHasUV(t, a.Original) {
			continue
		}
		hasUV[i] = true
		for k := 0; k < 3; k++ {
			u0 := t.Refs[k].VT
			u1 := t.Refs[(k+1)%3].VT
			key := makeUVEdgeKey(u0, u1)
			edges[key] = append(edges[key], i)
		}
	}
	for _, tris := range edges {
		for i := 1; i < len(tris); i++ {
			uf.union(tris[0], tris[i])
		}
	}

	groups := make(map[int][]int)
	for i := range work {
		if hasUV[i] {
			groups[uf.find(i)] = append(groups[uf.find(i)], i)
		}
	}

	maxArea := 0.0
	for i := range work {
		if area, ok := uvSignedArea(&work[i], a.Original); ok {
			maxArea = math.Max(maxArea, math.Abs(area))
		}
	}
	areaThreshold := math.Max(uvEpsilon, maxArea*1e-7)

	roots := make([]int, 0, len(groups))
	for root := range groups {
		roots = append(roots, root)
	}
	sort.Slice(roots, func(i, j int) bool {
		return groups[roots[i]][0] < groups[roots[j]][0]
	})

	a.UVIslands = make([]UVIsland, 0, len(groups))
	islandIndex := 0
	for _, root := range roots {
		members := groups[root]
		sort.Ints(members)
		island := UVIsland{Index: islandIndex, Triangles: len(members)}
		var signed, positive, negative float64
		var largest float64
		for _, idx := range members {
			area, ok := uvSignedArea(&work[idx], a.Original)
			if !ok || math.Abs(area) <= areaThreshold {
				continue
			}
			signed += area
			if area > 0 {
				positive += area
			} else {
				negative += -area
			}
			if math.Abs(area) > math.Abs(largest) {
				largest = area
			}
		}
		island.SignedArea = signed
		dominant := 0
		if math.Abs(signed) > areaThreshold {
			dominant = sign(signed)
		} else if math.Abs(largest) > areaThreshold {
			dominant = sign(largest)
		}

		if positive > areaThreshold && negative > areaThreshold {
			island.Mixed = true
		}
		if dominant < 0 {
			island.Mirrored = true
			island.Handedness = "clockwise (mirrored)"
		} else if dominant > 0 {
			island.Handedness = "counter-clockwise"
		} else {
			island.Handedness = "degenerate"
		}

		for _, idx := range members {
			if dominant == 0 {
				break
			}
			area, ok := uvSignedArea(&work[idx], a.Original)
			if !ok || math.Abs(area) <= areaThreshold || sign(area) == dominant {
				continue
			}
			t := &work[idx]
			t.Refs[1].VT, t.Refs[2].VT = t.Refs[2].VT, t.Refs[1].VT
			t.uvFixed = true
			island.Fixed++
		}
		a.UVIslands = append(a.UVIslands, island)
		islandIndex++
	}
	a.Stats.UVIslands = len(a.UVIslands)
	for _, island := range a.UVIslands {
		if island.Mirrored {
			a.Stats.MirroredUVIslands++
		}
		if island.Mixed {
			a.Stats.MixedUVIslands++
		}
	}
}

func (a *Audit) triangleHasUV(t *workTriangle, mesh *Mesh) bool {
	for _, ref := range t.Refs {
		if ref.VT < 0 || ref.VT >= len(mesh.TexCoords) {
			return false
		}
	}
	return true
}

func uvSignedArea(t *workTriangle, mesh *Mesh) (float64, bool) {
	if t.Refs[0].VT < 0 || t.Refs[1].VT < 0 || t.Refs[2].VT < 0 {
		return 0, false
	}
	a := mesh.TexCoords[t.Refs[0].VT]
	b := mesh.TexCoords[t.Refs[1].VT]
	c := mesh.TexCoords[t.Refs[2].VT]
	return b.Sub(a).Cross(c.Sub(a)) * 0.5, true
}

func sign(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}
