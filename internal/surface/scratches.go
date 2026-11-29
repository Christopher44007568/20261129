package surface

import (
	"math"
	"math/rand/v2"
)

// BuildScratches generates multi-directional fine abrasion segments. A handful
// of directional clusters supply a realistic brushing/scouring distribution;
// segments whose centerline would cut straight through a pressed trench are
// rejected so scratches never behave like a decal pasted over the groove.
func BuildScratches(grooves []*Groove, rng *rand.Rand, count int) []*Scratch {
	clusterAngles := []float64{
		math.Pi * 0.18,
		math.Pi * 0.62,
		math.Pi * 1.05,
		math.Pi * 1.42,
		-math.Pi * 0.35,
	}
	out := make([]*Scratch, 0, count)
	guard := 0
	for len(out) < count && guard < count*12 {
		guard++
		base := clusterAngles[rng.IntN(len(clusterAngles))]
		angle := base + (rng.Float64()-0.5)*0.5
		dir := Vec2{math.Cos(angle), math.Sin(angle)}

		var length float64
		switch rng.IntN(10) {
		case 0, 1:
			length = 120 + rng.Float64()*220 // long directional scours
		case 2:
			length = 12 + rng.Float64()*26 // short nicks
		default:
			length = 30 + rng.Float64()*105
		}

		center := Vec2{
			X: rng.Float64() * domainSize,
			Y: rng.Float64() * domainSize,
		}
		half := dir.Scale(length * 0.5)
		s := &Scratch{
			A:      center.Sub(half),
			B:      center.Add(half),
			Width:  0.4 + rng.Float64()*0.7,
			Depth:  0.012 + rng.Float64()*0.032,
			Raised: 0.008 + rng.Float64()*0.02,
			Phase:  rng.Float64() * 200,
			Jag:    0.25 + rng.Float64()*0.6,
			Dir2D:  dir,
		}
		if rng.IntN(10) == 0 { // a few deeper, wider gouges
			s.Width *= 1.5
			s.Depth *= 1.7
			s.Raised *= 1.4
		}
		if crossesGroove(s, grooves) && rng.Float64() < 0.8 {
			continue
		}
		out = append(out, s)
	}
	return out
}

// crossesGroove reports whether the segment centerline passes through a trench
// interior for a meaningful span, which would look like a pasted-on texture.
func crossesGroove(s *Scratch, grooves []*Groove) bool {
	const probes = 9
	hits := 0
	for i := 0; i <= probes; i++ {
		t := float64(i) / probes
		p := s.A.Add(s.B.Sub(s.A).Scale(t))
		for _, g := range grooves {
			if nearestPolylineDist(p, g.Points) < g.Width*0.85 {
				hits++
				break
			}
		}
	}
	// Both endpoints inside, or most of the body inside => reject.
	return hits >= 5
}

func nearestPolylineDist(p Vec2, pts []Vec2) float64 {
	best := math.Inf(1)
	for i := 0; i+1 < len(pts); i++ {
		d, _, _ := segmentInfo(p, pts[i], pts[i+1])
		if d < best {
			best = d
		}
	}
	return best
}
