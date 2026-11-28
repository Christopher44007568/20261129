package main

import "math"

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// dryCornerScene: two vertical walls meeting at a seam, small dry floor.
// Humidity is low everywhere; moss only survives at the damp seam/base.
func dryCornerScene() *Scene {
	const w, h = 800, 600
	leftWall := &Face{
		ID: 1, Slope: 90,
		Poly: []Pt{{0, 40}, {360, 110}, {360, 520}, {0, 520}},
		Elev: func(x, y float64) float64 { return 560 - y },
		Tint: [3]float64{1.02, 1.0, 0.96},
	}
	rightWall := &Face{
		ID: 2, Slope: 90,
		Poly: []Pt{{360, 110}, {800, 40}, {800, 520}, {360, 520}},
		Elev: func(x, y float64) float64 { return 560 - y },
		Tint: [3]float64{0.97, 0.98, 1.0},
	}
	floor := &Face{
		ID: 3, Slope: 6,
		Poly: []Pt{{0, 520}, {800, 520}, {800, 600}, {0, 600}},
		Elev: func(x, y float64) float64 { return 600 - y + (400-x)*0.02 },
		Tint: [3]float64{0.95, 0.93, 0.9},
	}
	wet := func(s *Surface, x, y int, nz *valueNoise) float64 {
		i := s.idx(x, y)
		fid := s.face[i]
		damp := clamp01(1-(520-float64(y))/90) * 0.55
		film := nz.fbm(float64(x)*0.02, float64(y)*0.02, 3) * 0.12
		switch fid {
		case 1, 2:
			seam := clamp01(1-math.Abs(float64(x)-360)/26) * 0.35
			return clamp01(0.04 + film + damp + seam)
		case 3:
			return clamp01(0.08 + film*0.8 + damp*0.4)
		}
		return 0
	}
	return &Scene{
		Name: "dry_corner", W: w, H: h,
		Faces:        []*Face{floor, leftWall, rightWall},
		Wet:          wet,
		CrackSeeds:   4,
		Aggregates:   2600,
		RainCount:    5,
		RainDir:      Pt{0.06, 1},
		RainStrength: 0.25,
		Seed:         101,
		SkyTop:       [3]float64{0.78, 0.76, 0.72},
		SkyBottom:    [3]float64{0.7, 0.69, 0.66},
	}
}

// wetBaseScene: a damp retaining wall, wet ground with puddles and a
// hanging fascia slab whose center must stay moss-free.
func wetBaseScene() *Scene {
	const w, h = 800, 600
	fascia := &Face{
		ID: 1, Slope: 90, Hanging: true,
		Poly: []Pt{{220, 60}, {600, 60}, {600, 150}, {220, 150}},
		Elev: func(x, y float64) float64 { return 700 - y },
		Tint: [3]float64{0.94, 0.95, 0.98},
	}
	wall := &Face{
		ID: 2, Slope: 90,
		Poly: []Pt{{90, 200}, {720, 200}, {720, 470}, {90, 470}},
		Elev: func(x, y float64) float64 { return 500 - y },
		Tint: [3]float64{1.0, 0.99, 0.95},
	}
	ground := &Face{
		ID: 3, Slope: 5,
		Poly: []Pt{{30, 470}, {770, 470}, {800, 600}, {0, 600}},
		Elev: func(x, y float64) float64 {
			return 600 - y + (400-x)*0.015
		},
		Tint: [3]float64{0.92, 0.9, 0.86},
	}
	wet := func(s *Surface, x, y int, nz *valueNoise) float64 {
		i := s.idx(x, y)
		fx, fy := float64(x), float64(y)
		basin := 1 - nz.fbm(fx*0.012, fy*0.012, 4)
		switch s.face[i] {
		case 1: // hanging fascia: only drip moisture at the lower edge
			return clamp01(clamp01(1-(150-fy)/26) * (0.25 + basin*0.3))
		case 2: // wall: capillary rise from the base plus seepage streaks
			base := clamp01(1-(470-fy)/150) * 0.85
			seep := math.Pow(nz.fbm(fx*0.03, fy*0.008, 3), 3) * 0.35
			return clamp01(0.12 + base + seep)
		case 3: // ground: widespread pooling in noise basins
			return clamp01(0.35 + math.Pow(basin, 1.6)*0.75)
		}
		return 0
	}
	return &Scene{
		Name: "wet_base", W: w, H: h,
		Faces:        []*Face{ground, wall, fascia},
		Wet:          wet,
		CrackSeeds:   5,
		Aggregates:   3000,
		RainCount:    42,
		RainDir:      Pt{0.04, 1},
		RainStrength: 0.7,
		Seed:         202,
		SkyTop:       [3]float64{0.62, 0.68, 0.74},
		SkyBottom:    [3]float64{0.74, 0.78, 0.8},
	}
}

// roofScene: sloped concrete roof draining toward a hanging vertical
// fascia, with low-spot pooling and slope-aligned rain tracks.
func roofScene() *Scene {
	const w, h = 800, 600
	roof := &Face{
		ID: 1, Slope: 34,
		Poly: []Pt{{120, 180}, {700, 330}, {660, 455}, {60, 320}},
		Elev: func(x, y float64) float64 {
			// elevation falls toward the lower-right fascia edge
			return 700 - (0.35*x + 0.9*y)
		},
		Tint: [3]float64{1.03, 1.0, 0.97},
	}
	fascia := &Face{
		ID: 2, Slope: 90, Hanging: true,
		Poly: []Pt{{700, 330}, {770, 348}, {750, 470}, {660, 455}},
		Elev: func(x, y float64) float64 { return 500 - y },
		Tint: [3]float64{0.95, 0.96, 1.0},
	}
	ground := &Face{
		ID: 3, Slope: 3,
		Poly: []Pt{{0, 470}, {800, 470}, {800, 600}, {0, 600}},
		Elev: func(x, y float64) float64 { return 600 - y },
		Tint: [3]float64{0.9, 0.92, 0.88},
	}
	wet := func(s *Surface, x, y int, nz *valueNoise) float64 {
		i := s.idx(x, y)
		fx, fy := float64(x), float64(y)
		basin := 1 - nz.fbm(fx*0.014, fy*0.014, 4)
		switch s.face[i] {
		case 1: // roof: wetter toward the draining lower edge and basins
			drain := clamp01((fy-180)/270) * 0.45
			return clamp01(0.18 + drain + math.Pow(basin, 1.5)*0.5)
		case 2: // hanging fascia: only top run-on and bottom drip edges
			top := clamp01(1-(fy-330)/30) * 0.3
			bot := clamp01(1-(470-fy)/26) * 0.35
			return clamp01(top + bot + basin*0.12)
		case 3:
			return clamp01(0.3 + math.Pow(basin, 1.7)*0.6)
		}
		return 0
	}
	return &Scene{
		Name: "roof", W: w, H: h,
		Faces:        []*Face{ground, roof, fascia},
		Wet:          wet,
		CrackSeeds:   4,
		Aggregates:   2800,
		RainCount:    36,
		RainDir:      Pt{0.35, 0.94},
		RainStrength: 0.65,
		Seed:         303,
		SkyTop:       [3]float64{0.45, 0.58, 0.72},
		SkyBottom:    [3]float64{0.76, 0.8, 0.82},
	}
}
