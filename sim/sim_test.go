package sim

import "testing"

func newTestSurface(t *testing.T) *Surface {
	t.Helper()
	s := NewSurface(42)
	for i := range s.Rust {
		if s.Seal[i] {
			continue
		}
		s.Damage[i] = 0
		s.Humid[i] = 0.8
		s.Moist[i] = 0.8
	}
	return s
}

func TestSeamsBlockSpread(t *testing.T) {
	s := newTestSurface(t)
	// Find a vertical (longitude) seam with open cells both above and below.
	sealX, sealY := -1, -1
	for x := 0; x < s.W && sealX < 0; x++ {
		for y := 20; y < s.H-20; y++ {
			i := s.idx(x, y)
			above := s.idx(x, y-6)
			below := s.idx(x, y+6)
			if s.Seal[i] && !s.Seal[above] && !s.Seal[below] {
				sealX, sealY = x, y
				break
			}
		}
	}
	t.Logf("vertical seam at x=%d y=%d", sealX, sealY)
	if sealX < 0 {
		t.Fatal("no usable vertical seam found")
	}
	src := s.idx(sealX, sealY-2)
	s.Rust[src] = 1
	s.Age[src] = 200
	s.Damage[src] = 1
	for step := 0; step < 60; step++ {
		s.Step()
	}
	for i := range s.Seal {
		if s.Seal[i] && s.Rust[i] > 0.001 {
			t.Fatalf("rust crossed sealed seam at %d, rust=%.4f", i, s.Rust[i])
		}
	}
	otherSide := s.idx(sealX, sealY+3)
	if s.Rust[otherSide] > 0.01 {
		t.Fatalf("rust appeared on far side of seam: %.3f", s.Rust[otherSide])
	}
}

func TestInitiationOnlyOnDamage(t *testing.T) {
	s := newTestSurface(t)
	for i := range s.Damage {
		s.Damage[i] = 0
	}
	for step := 0; step < 80; step++ {
		s.Step()
	}
	for i := range s.Rust {
		if s.Rust[i] > 0 {
			t.Fatalf("rust initiated on undamaged coating at %d", i)
		}
	}

	// A single damaged wet cell must eventually nucleate.
	target := s.idx(s.W/3, s.H/2)
	if s.Seal[target] {
		target = s.idx(s.W/3+8, s.H/2)
	}
	s.Damage[target] = 1
	nucleated := false
	for step := 0; step < 400; step++ {
		s.Step()
		if s.Rust[target] > 0.05 {
			nucleated = true
			break
		}
	}
	if !nucleated {
		t.Fatal("damaged cell never nucleated rust")
	}
}

func TestGrowthBiasDownhill(t *testing.T) {
	s := newTestSurface(t)
	y := s.H / 2
	for x := 0; x < s.W; x++ {
		i := s.idx(x, y)
		if s.Seal[i] {
			continue
		}
		s.Rust[i] = 1
		s.Age[i] = 10
	}
	for step := 0; step < 12; step++ {
		s.Step()
	}
	// Symmetric distances so the comparison isolates directional bias.
	south := averageBand(s, y+5, y+7)
	north := averageBand(s, y-7, y-5)
	if south <= north {
		t.Fatalf("no downhill growth bias: south=%.3f north=%.3f", south, north)
	}
}

func averageBand(s *Surface, y0, y1 int) float64 {
	sum, n := 0.0, 0
	for y := y0; y <= y1; y++ {
		if y < 0 || y >= s.H {
			continue
		}
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			if !s.Seal[i] {
				sum += s.Rust[i]
				n++
			}
		}
	}
	return sum / float64(n)
}

func TestHumidityGradient(t *testing.T) {
	s := NewSurface(7)
	south, north := 0.0, 0.0
	for x := 0; x < s.W; x++ {
		south += s.Humid[s.idx(x, s.H-5)]
		north += s.Humid[s.idx(x, 5)]
	}
	south /= float64(s.W)
	north /= float64(s.W)
	if south <= north {
		t.Fatalf("expected wetter south: south=%.3f north=%.3f", south, north)
	}
}

func TestSpallingExposesMetal(t *testing.T) {
	s := newTestSurface(t)
	y, x := s.H/3, s.W/3
	if s.Seal[s.idx(x, y)] {
		x += 10
	}
	for dy := -6; dy <= 6; dy++ {
		for dx := -6; dx <= 6; dx++ {
			i := s.idx(s.wrapX(x+dx), y+dy)
			if s.Seal[i] {
				continue
			}
			s.Rust[i] = 1
			s.Age[i] = 200
		}
	}
	flaked := false
	for step := 0; step < 120; step++ {
		beforeSpalled := make([]bool, len(s.Spalled))
		copy(beforeSpalled, s.Spalled)
		s.Step()
		for i := range s.Spalled {
			if s.Spalled[i] && !beforeSpalled[i] {
				flaked = true
				if s.Rust[i] > 0.002 {
					t.Fatalf("spalled cell retained rust %.3f", s.Rust[i])
				}
				smp := s.SampleAt(i%s.W, i/s.W, 0)
				if smp.Metalness < 0.5 {
					t.Fatalf("spalled cell not metallic: %.2f", smp.Metalness)
				}
			}
		}
	}
	if !flaked {
		t.Fatal("mature crust never flaked")
	}
}
