package sim

// Flaking thresholds. Mature, saturated crust becomes eligible; an FBM stress
// field decides where patches actually detach so flakes are coherent regions.
const (
	flakeMinAge  = 55
	flakeMinRust = 0.6
	flakeStress  = 0.6
	flakeSeedP   = 0.0025
)

// stressAt is shared by seed selection and patch growth so both follow the
// same low-frequency stress field, keeping each flake one coherent sheet.
func stressAt(s *Surface, x, y int) float64 {
	px, py, pz := s.Point(x, y)
	return FBM3D(px*2.2+20, py*2.2, pz*2.2-12, 3, 9917)
}

// maybeFlake converts mature rust clusters into spalled patches. Candidate
// cells seed a bounded flood fill, so each event removes an irregular sheet of
// crust rather than isolated random cells.
func (s *Surface) maybeFlake() {
	rng := s.Rng
	for y := 1; y < s.H-1; y++ {
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			if s.Seal[i] || s.Spalled[i] || s.Rust[i] < flakeMinRust || s.Age[i] < flakeMinAge {
				continue
			}
			stress := stressAt(s, x, y)
			if stress <= flakeStress || rng.Float64() >= flakeSeedP {
				continue
			}
			if s.adjacentToSeal(x, y) {
				continue
			}
			s.growFlake(x, y, rng)
		}
	}
}

// adjacentToSeal reports whether any 4-neighbor is a sealed weld cell.
func (s *Surface) adjacentToSeal(x, y int) bool {
	for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		nx, ny := s.wrapX(x+d[0]), y+d[1]
		if ny < 0 || ny >= s.H {
			continue
		}
		if s.Seal[s.idx(nx, ny)] {
			return true
		}
	}
	return false
}

// growFlake removes one irregular patch via a randomized BFS. Sealed seams
// always terminate the expansion, keeping flake sheets inside one panel.
func (s *Surface) growFlake(sx, sy int, rng *PCG) {
	target := rng.Intn(160) + 90
	type cell struct{ x, y int }
	queue := []cell{{sx, sy}}
	seen := map[int]bool{s.idx(sx, sy): true}
	removed := 0
	for len(queue) > 0 && removed < target {
		k := rng.Intn(len(queue))
		c := queue[k]
		queue = append(queue[:k], queue[k+1:]...)
		i := s.idx(c.x, c.y)
		if s.Seal[i] || s.adjacentToSeal(c.x, c.y) ||
			s.Spalled[i] || s.Rust[i] < flakeMinRust*0.7 {
			continue
		}
		stress := stressAt(s, c.x, c.y)
		if stress < flakeStress-0.05 {
			continue
		}
		s.Spalled[i] = true
		s.SpallAge[i] = 0
		s.Rust[i] = 0
		s.Age[i] = 0
		removed++
		for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			nx, ny := s.wrapX(c.x+d[0]), c.y+d[1]
			if ny < 1 || ny >= s.H-1 {
				continue
			}
			ni := s.idx(nx, ny)
			// Flake sheets must terminate one cell before any weld seam.
			if s.Seal[ni] {
				continue
			}
			if !seen[ni] {
				seen[ni] = true
				queue = append(queue, cell{nx, ny})
			}
		}
	}
}
