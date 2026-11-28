package obj

import "math"

type edgeKey struct {
	A, B int
}

type halfEdge struct {
	Tri      int
	From, To int
}

type edgeLink struct {
	To        int
	NeedsFlip bool
}

func makeEdgeKey(a, b int) edgeKey {
	if a > b {
		a, b = b, a
	}
	return edgeKey{A: a, B: b}
}

// correctWinding makes adjacent triangle windings agree across every shared
// position edge. Each connected component has two global orientations; supplied
// normals and, for closed shells, signed volume choose the least destructive
// one. Correct triangles therefore stay untouched unless topology requires a
// flip.
func (a *Audit) correctWinding(work []workTriangle) {
	edges := make(map[edgeKey][]halfEdge)
	for i, t := range work {
		for k := 0; k < 3; k++ {
			from := t.Refs[k].V
			to := t.Refs[(k+1)%3].V
			key := makeEdgeKey(from, to)
			edges[key] = append(edges[key], halfEdge{Tri: i, From: from, To: to})
		}
	}

	adj := make([][]edgeLink, len(work))
	for _, uses := range edges {
		for i := 0; i < len(uses); i++ {
			for j := i + 1; j < len(uses); j++ {
				if uses[i].Tri == uses[j].Tri {
					continue
				}
				needsFlip := uses[i].From == uses[j].From && uses[i].To == uses[j].To
				adj[uses[i].Tri] = append(adj[uses[i].Tri], edgeLink{To: uses[j].Tri, NeedsFlip: needsFlip})
				adj[uses[j].Tri] = append(adj[uses[j].Tri], edgeLink{To: uses[i].Tri, NeedsFlip: needsFlip})
			}
		}
	}

	parity := make([]int, len(work))
	for i := range parity {
		parity[i] = -1
	}
	for seed := range work {
		if parity[seed] >= 0 {
			continue
		}
		parity[seed] = 0
		component := []int{seed}
		queue := []int{seed}
		conflict := false
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, link := range adj[cur] {
				want := parity[cur]
				if link.NeedsFlip {
					want ^= 1
				}
				if parity[link.To] < 0 {
					parity[link.To] = want
					component = append(component, link.To)
					queue = append(queue, link.To)
				} else if parity[link.To] != want {
					conflict = true
				}
			}
		}
		if conflict {
			a.warningf("surface component at triangle %d is non-orientable; used best-effort winding", seed+1)
		}
		rootFlip := a.chooseComponentOrientation(work, component, parity, edges)
		for _, idx := range component {
			if parity[idx]^rootFlip == 1 {
				a.flipTriangle(&work[idx])
			}
		}
	}
}

func (a *Audit) chooseComponentOrientation(work []workTriangle, component, parity []int, edges map[edgeKey][]halfEdge) int {
	if isClosedComponent(component, edges) {
		tris := make([]Triangle, len(component))
		flips0 := make([]bool, len(component))
		for i, idx := range component {
			tris[i] = work[idx].Triangle
			flips0[i] = parity[idx] == 1
		}
		v0 := signedVolume(tris, a.Original, flips0)
		if math.Abs(v0) > geomEpsilon {
			if -v0 > v0 {
				return 1
			}
			return 0
		}
	}

	var score0, score1 float64
	hinted := false
	for _, idx := range component {
		t := &work[idx]
		if t.hintCount == 0 || t.degenerate {
			continue
		}
		hinted = true
		weight := t.area * float64(t.hintCount)
		s := t.geoNormal.Dot(t.normalHint) * weight
		if parity[idx] == 0 {
			score0 += s
			score1 -= s
		} else {
			score0 -= s
			score1 += s
		}
	}
	if hinted && math.Abs(score0-score1) > geomEpsilon {
		if score1 > score0 {
			return 1
		}
		return 0
	}
	return 0
}

func isClosedComponent(component []int, edges map[edgeKey][]halfEdge) bool {
	inComponent := make(map[int]bool, len(component))
	for _, idx := range component {
		inComponent[idx] = true
	}
	counts := make(map[edgeKey]int)
	for key, uses := range edges {
		for _, use := range uses {
			if inComponent[use.Tri] {
				counts[key]++
			}
		}
	}
	for key, count := range counts {
		if count != 2 {
			return false
		}
		_ = key
	}
	return len(counts) > 0
}
