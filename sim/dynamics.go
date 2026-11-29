package sim

// Dynamics constants tuned so snapshots near steps 30/110/230 read as
// new-metal, half-rusted and old-rust states.
const (
	rateRecharge = 0.012
	rateDiffuse  = 0.12
	rateAdvect   = 0.1
	rateInitiate = 0.016
	rateSpread   = 0.11
	rateRust     = 0.03
	rateAge      = 1.0
)

// openNeighbor returns the neighbor index and true when the link between cell
// i and the neighbor is usable. Sealed cells block every link they touch.
func (s *Surface) openNeighbor(i, x, y int) (int, bool) {
	if y < 0 || y >= s.H {
		return 0, false
	}
	x = s.wrapX(x)
	j := s.idx(x, y)
	if s.Seal[i] || s.Seal[j] {
		return 0, false
	}
	return j, true
}

// Step advances every field by one discrete time step. All updates use double
// buffering so propagation order cannot bias the growth direction.
func (s *Surface) Step() {
	clear(s.rustNext)
	clear(s.moistNext)
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			if s.Seal[i] {
				s.moistNext[i] = 0
				s.rustNext[i] = 0
				continue
			}
			s.stepMoisture(i, x, y)
			s.stepRust(i, x, y)
		}
	}
	s.Moist, s.moistNext = s.moistNext, s.Moist
	s.Rust, s.rustNext = s.rustNext, s.Rust

	for i := range s.Rust {
		if s.Rust[i] > 0.02 {
			s.Age[i] += rateAge
		}
		if s.Spalled[i] {
			s.SpallAge[i] += 1
		}
	}
	s.maybeFlake()
}

// stepMoisture drives the dynamic water film toward the static humidity mask,
// diffuses it across open links and lets gravity pull it downhill (south).
func (s *Surface) stepMoisture(i, x, y int) {
	m := s.Moist[i]
	delta := rateRecharge * (s.Humid[i] - m)

	links := [4][2]int{{x, y - 1}, {x, y + 1}, {x - 1, y}, {x + 1, y}}
	open := 0
	diff := 0.0
	for _, l := range links {
		if j, ok := s.openNeighbor(i, l[0], l[1]); ok {
			open++
			diff += s.Moist[j] - m
		}
	}
	if open > 0 {
		delta += rateDiffuse * diff / float64(open)
	}

	// Advection: wet cells trade moisture with the downhill neighbor so water
	// accumulates below without draining the whole shell dry.
	if j, ok := s.openNeighbor(i, x, y+1); ok && y+1 < s.H {
		below := s.Moist[j]
		flow := rateAdvect * s.DownY[i] * (m - below)
		delta -= flow
		s.moistNext[j] += flow
	}
	s.moistNext[i] = clamp01(m + delta)
}

// stepRust handles seed initiation on damaged coating and directional spread.
func (s *Surface) stepRust(i, x, y int) {
	r := s.Rust[i]
	wet := s.Moist[i]

	if r == 0 && !s.Spalled[i] && s.Damage[i] > 0.25 {
		// Initiation probability peaks where scratches meet trapped moisture.
		p := rateInitiate * s.Damage[i] * (0.2 + 0.8*wet) * (0.4 + s.Humid[i])
		if s.Rng.Float64() < p {
			r = 0.08
		}
	}

	downhill := -s.DownY[i] // positive strength of gravity toward grid south
	candidates := [4][2]int{
		{x, y - 1}, {x, y + 1}, {x - 1, y}, {x + 1, y},
	}
	// Receiving weights: the north neighbor (candidate 0) sheds oxide
	// downhill into this cell, so it gets the largest weight; the south
	// neighbor must push uphill and is correspondingly suppressed.
	weights := [4]float64{
		1 + 2.4*downhill,
		1 - 0.65*downhill,
		1.0, 1.0,
	}

	flux := 0.0
	for k, c := range candidates {
		j, ok := s.openNeighbor(i, c[0], c[1])
		if !ok || s.Rust[j] == 0 {
			continue
		}
		lw := weights[k] * (0.3 + 0.7*s.Moist[j]) * (0.35 + 0.65*s.Humid[j])
		flux += s.Rust[j] * lw
	}
	flux *= 0.25

	// Downwind drip: wet, saturated crust two cells north reaches here.
	if y-2 >= 0 {
		if j, ok := s.openNeighbor(i, x, y-2); ok && s.Rust[j] > 0.4 && s.Moist[j] > 0.55 {
			flux += 0.5 * s.Rust[j] * s.Moist[j]
		}
	}

	if r > 0 {
		// Existing oxide keeps reacting while wet; dry cells mature slowly.
		r += rateRust * (0.15 + 0.85*wet) * (1 - r)
	}
	if flux > 0 {
		r += rateSpread * flux * (1 - r) * (0.5 + 0.5*wet)
	}

	// Spalled steel is clean metal again and re-rusts only reluctantly.
	if s.Spalled[i] {
		r *= 0.985
	}
	s.rustNext[i] = clamp01(r)
}
