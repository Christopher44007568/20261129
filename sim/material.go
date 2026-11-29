package sim

import "math"

// RGB is a linear-ish float color in [0,1].
type RGB struct{ R, G, B float64 }

func (c RGB) scale(k float64) RGB { return RGB{c.R * k, c.G * k, c.B * k} }
func mixRGB(a, b RGB, t float64) RGB {
	return RGB{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
	}
}

var (
	steelNew   = RGB{0.62, 0.66, 0.70}
	steelDark  = RGB{0.30, 0.33, 0.36}
	steelSpall = RGB{0.36, 0.38, 0.40}
	rustYoung  = RGB{0.82, 0.4, 0.14}
	rustMid    = RGB{0.6, 0.24, 0.08}
	rustOld    = RGB{0.34, 0.14, 0.06}
	sealColor  = RGB{0.05, 0.06, 0.07}
	pitColor   = RGB{0.10, 0.09, 0.08}
)

// Sample describes material properties at one surface point.
type Sample struct {
	Albedo    RGB
	Rough     float64
	Height    float64 // bump height, positive = raised crust
	Metalness float64
}

// SampleAt evaluates the surface at grid coordinates with a per-object yaw
// offset, so three spheres sharing one simulation still differ visually.
func (s *Surface) SampleAt(x, y int, yaw float64) Sample {
	x = s.wrapX(x + int(math.Round(yaw*float64(s.W)/(2*math.Pi))))
	if y < 0 {
		y = 0
	}
	if y >= s.H {
		y = s.H - 1
	}
	i := s.idx(x, y)
	px, py, pz := s.Point(x, y)
	grain := FBM3D(px*14, py*14, pz*14, 3, 77)
	fine := FBM3D(px*46+5, py*46, pz*46-8, 2, 313)

	if s.Seal[i] {
		return Sample{
			Albedo:    mixRGB(sealColor, RGB{0.12, 0.13, 0.14}, grain*0.6),
			Rough:     0.35 + grain*0.2,
			Height:    -0.5 + 0.05*grain,
			Metalness: 0.1,
		}
	}

	// Base steel with subtle rolling grain and micro-scratches.
	steel := mixRGB(steelNew, steelDark, 0.35*grain+0.2*fine)
	if s.Damage[i] > 0.25 {
		steel = mixRGB(steel, steelDark.scale(0.8), 0.4*s.Damage[i])
	}

	r := s.Rust[i]
	// Rust color darkens with age, matching mature hematite vs fresh oxide.
	rust := mixRGB(rustYoung, rustMid, clamp01(s.Age[i]/90))
	rust = mixRGB(rust, rustOld, clamp01((s.Age[i]-120)/120))
	rust = mixRGB(rust, rust.scale(0.8+0.4*grain), 0.5*fine)

	var albedo RGB
	var rough, height, metal float64
	if s.Spalled[i] {
		// Exposed carbon steel: darker, pitted, ringed by a thin oxide rim.
		albedo = mixRGB(steelSpall, pitColor, 0.45*(1-fine))
		if s.SpallAge[i] < 12 {
			albedo = mixRGB(rustMid, albedo, clamp01(s.SpallAge[i]/12))
		}
		rough = 0.65 + 0.25*grain
		height = -0.55 + 0.15*fine
		metal = 0.7
		// Oxide rim: nearest rusted neighbors warm the flake edge.
		if s.rimRust(x, y) > 0.5 {
			albedo = mixRGB(albedo, rustMid, 0.35)
		}
	} else if r > 0.001 {
		// Suppress faint oxide so only established corrosion visibly stains
		// the steel; otherwise the whole sphere washes uniformly orange.
		t := clamp01((r - 0.12) / 0.7)
		t = t * t
		albedo = mixRGB(steel, rust, t)
		rough = 0.28 + 0.55*t
		height = 0.6*t + 0.15*grain*t
		metal = 0.9*(1-t) + 0.05*t
	} else {
		albedo = steel
		rough = 0.24 + 0.12*grain
		height = -0.05 + 0.06*fine
		metal = 0.95
	}
	return Sample{Albedo: albedo, Rough: clamp01(rough), Height: height, Metalness: metal}
}

// rimRust reports how strongly a spalled cell borders surviving crust.
func (s *Surface) rimRust(x, y int) float64 {
	best := 0.0
	for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		nx, ny := s.wrapX(x+d[0]), y+d[1]
		if ny < 0 || ny >= s.H {
			continue
		}
		j := s.idx(nx, ny)
		if r := s.Rust[j]; r > best {
			best = r
		}
	}
	return best
}
