package sim

import "math"

// Seam layout. Two longitudes and two latitudes form the welded panel joints.
// Each seam is several cells wide and acts as an absolute corrosion barrier.
var seamLons = []float64{-math.Pi / 2, math.Pi / 2}
var seamLats = []float64{math.Pi / 6, -math.Pi / 6}

const seamHalfWidth = 2 // cells on each side of the seam centerline

// buildSeams marks sealed cells and records a soft distance field used to add
// "edge shoulder" damage where the coating lifts next to a weld.
func (s *Surface) buildSeams() {
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			lon, lat := s.LatLon(x, y)
			i := s.idx(x, y)
			for _, sl := range seamLons {
				d := math.Abs(angleDiff(lon, sl)) * float64(s.W) / (2 * math.Pi)
				if d <= seamHalfWidth {
					s.Seal[i] = true
				}
			}
			for _, sl := range seamLats {
				// Rows per radian of latitude.
				d := math.Abs(lat-sl) * float64(s.H) / math.Pi
				if d <= seamHalfWidth {
					s.Seal[i] = true
				}
			}
		}
	}
}

// buildHumidity combines large-scale climate variation with a gravity-led
// drainage gradient: lower latitudes stay wet longer, and an FBM field breaks
// the pattern into coherent damp regions instead of random per-cell noise.
func (s *Surface) buildHumidity(seed uint64) {
	for y := 0; y < s.H; y++ {
		_, lat := s.LatLon(0, y)
		// lat = +pi/2 at the north pole, -pi/2 at the south pole.
		// The south (downhill) side traps water: 0.35 north, 0.95 south.
		drainage := 0.65 - 0.6*lat/math.Pi
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			px, py, pz := s.Point(x, y)
			climate := FBM3D(px*2.1+7, py*2.1-3, pz*2.1+11, 4, seed^0x51ED)
			pockets := FBM3D(px*6.5-2, py*6.5+9, pz*6.5, 3, seed^0xB011)
			h := 0.7*climate + 0.3*pockets
			s.Humid[i] = clamp01(0.06 + 0.42*h + 0.7*(drainage-0.5))
		}
	}
}

// buildDamage lays down micro-scratches, isolated pits and coating lift along
// seam shoulders. Damaged cells are the only places corrosion can initiate.
func (s *Surface) buildDamage(seed uint64) {
	rng := NewPCG(seed ^ 0xDADADA)

	// Edge shoulders: coating damaged within a narrow band beside every seal.
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			if s.Seal[i] {
				continue
			}
			d := s.distanceToSeal(x, y)
			if d > seamHalfWidth && d <= seamHalfWidth+3 {
				shoulder := 1 - float64(d-seamHalfWidth)/4
				px, py, pz := s.Point(x, y)
				n := FBM3D(px*9, py*9, pz*9, 2, seed^0x5EA1)
				if n > 0.38 {
					s.Damage[i] = math.Max(s.Damage[i], clamp01(shoulder*(0.4+n)))
				}
			}
		}
	}

	// Scratches: short polylines following random great-circle-ish headings.
	for k := 0; k < 90; k++ {
		x0 := rng.Intn(s.W)
		y0 := rng.Intn(s.H)
		heading := rng.Range(-math.Pi, math.Pi)
		length := rng.Range(18, 90)
		steps := int(length)
		cx, cy := float64(x0), float64(y0)
		dx, dy := math.Cos(heading), math.Sin(heading)
		for t := 0; t < steps; t++ {
			ix, iy := int(math.Round(cx)), int(math.Round(cy))
			if iy < 0 || iy >= s.H {
				break
			}
			ix = s.wrapX(ix)
			i := s.idx(ix, iy)
			if !s.Seal[i] {
				s.Damage[i] = math.Max(s.Damage[i], rng.Range(0.55, 1))
			}
			// Scratches cannot cut through sealed seams; stop on contact.
			nx, ny := s.wrapX(ix+int(math.Round(dx))), iy+int(math.Round(dy))
			if ny >= 0 && ny < s.H && s.Seal[s.idx(nx, ny)] {
				break
			}
			cx += dx
			cy += dy
		}
	}

	// Pits: small point defects scattered sparsely.
	for k := 0; k < 1400; k++ {
		x := rng.Intn(s.W)
		y := rng.Intn(s.H)
		i := s.idx(x, y)
		if !s.Seal[i] && rng.Float64() < 0.7 {
			s.Damage[i] = math.Max(s.Damage[i], rng.Range(0.3, 0.9))
		}
	}
}

// distanceToSeal returns the Chebyshev-ish grid distance to the nearest seam.
func (s *Surface) distanceToSeal(x, y int) float64 {
	lon, lat := s.LatLon(x, y)
	best := 1e9
	for _, sl := range seamLons {
		d := math.Abs(angleDiff(lon, sl)) * float64(s.W) / (2 * math.Pi)
		if d < best {
			best = d
		}
	}
	latRow := float64(s.H) / math.Pi
	for _, sl := range seamLats {
		d := math.Abs(lat-sl) * latRow
		if d < best {
			best = d
		}
	}
	return best
}

// angleDiff returns the wrapped difference a-b in [-pi, pi].
func angleDiff(a, b float64) float64 {
	d := a - b
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}
