package sim

import "testing"

// TestFlakesRespectSeams runs a full weathering cycle and verifies no spalled
// patch ever reaches a sealed cell, and rust never crosses a seam.
func TestFlakesRespectSeams(t *testing.T) {
	s := NewSurface(99)
	for step := 0; step < 230; step++ {
		s.Step()
	}
	for i := range s.Seal {
		if !s.Seal[i] {
			continue
		}
		if s.Spalled[i] {
			t.Fatalf("flaking crossed seam at cell %d", i)
		}
		if s.Rust[i] > 0.001 {
			t.Fatalf("rust reached sealed cell %d: %.4f", i, s.Rust[i])
		}
	}

	// Every spalled open cell must border only open (never sealed) cells that
	// are part of the same panel, proving flake sheets stop at weld lines.
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			if !s.Spalled[i] {
				continue
			}
			for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
				nx, ny := s.wrapX(x+d[0]), y+d[1]
				if ny < 0 || ny >= s.H {
					continue
				}
				if s.Seal[s.idx(nx, ny)] {
					t.Fatalf("spalled cell (%d,%d) directly touches seam", x, y)
				}
			}
		}
	}
}

// TestNewMetalStaysClean confirms the early snapshot is dominated by bare
// steel with only trace corrosion.
func TestNewMetalStaysClean(t *testing.T) {
	s := NewSurface(20261129)
	for step := 0; step < 20; step++ {
		s.Step()
	}
	sum, n := 0.0, 0
	for i := range s.Rust {
		if !s.Seal[i] {
			sum += s.Rust[i]
			n++
		}
	}
	mean := sum / float64(n)
	if mean > 0.03 {
		t.Fatalf("new-metal stage too rusty: mean=%.4f", mean)
	}
}
