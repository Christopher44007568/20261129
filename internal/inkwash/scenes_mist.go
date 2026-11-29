package inkwash

func mistScene(w, h int) scene {
	x := func(v float64) float64 { return v * float64(w) / 1600 }
	y := func(v float64) float64 { return v * float64(h) / 1000 }
	xw := func(v float64) float64 { return v * float64(w) / 1600 }
	yh := func(v float64) float64 { return v * float64(h) / 1000 }
	peaks := func(src []peak) []peak {
		out := make([]peak, len(src))
		for i, p := range src {
			out[i] = peak{x(p.x), y(p.y), xw(p.width), yh(p.height), p.power}
		}
		return out
	}

	layers := make([]*layer, 0, 12)
	layers = append(layers, makeAtmosphere(w, h, 0x9111, 0.02, 0.032))
	layers = append(layers, makeMountain(w, h, 0x9201, 0.08, y(610), 0.135, yh(44), peaks([]peak{
		{80, 390, 190, 235, 1.15}, {250, 300, 180, 330, 1.2}, {410, 410, 170, 220, 1.25},
		{610, 480, 180, 155, 1.35}, {800, 350, 210, 275, 1.2}, {1010, 420, 190, 210, 1.25},
		{1210, 285, 210, 350, 1.15}, {1410, 380, 190, 240, 1.25}, {1580, 300, 180, 320, 1.2},
	})))
	layers = append(layers, makeFogBand(w, h, 0x9301, 0.16, y(430), y(635), 0.82))
	layers = append(layers, makeMountain(w, h, 0x9202, 0.22, y(745), 0.205, yh(34), peaks([]peak{
		{70, 620, 260, 175, 1.25}, {340, 520, 250, 275, 1.2}, {570, 640, 190, 155, 1.3},
		{890, 670, 230, 125, 1.45}, {1110, 540, 260, 250, 1.2}, {1380, 480, 250, 300, 1.2},
		{1600, 620, 200, 190, 1.3},
	})))
	layers = append(layers, makeFogBand(w, h, 0x9302, 0.34, y(520), y(755), 0.91))
	layers = append(layers, makeMountain(w, h, 0x9203, 0.41, y(890), 0.335, yh(28), peaks([]peak{
		{-30, 700, 280, 270, 1.2}, {240, 650, 240, 300, 1.2}, {450, 760, 190, 170, 1.35},
	})))
	layers = append(layers, makeMountain(w, h, 0x9204, 0.45, y(920), 0.31, yh(26), peaks([]peak{
		{1250, 700, 250, 300, 1.2}, {1470, 620, 260, 350, 1.15}, {1660, 760, 210, 215, 1.3},
	})))
	layers = append(layers, makeFogBand(w, h, 0x9303, 0.54, y(650), y(875), 0.82))
	layers = append(layers, mistBoat(w, h, x(735), y(838), 1.15))
	layers = append(layers, mistNearBank(w, h, x, y))
	layers = append(layers, mistReeds(w, h, x, y))
	layers = append(layers, mistBirds(w, h, x, y))
	return scene{name: "mist", seed: 0x9a9b9c, layers: layers}
}

func mistNearBank(w, h int, x, y func(float64) float64) *layer {
	l := makeRocks(w, h, 0x9405, 0.74, 0.65, []rock{
		{x(145), y(1040), x(430), y(205), -0.04, 0.19, 0x91},
		{x(455), y(1055), x(245), y(135), 0.08, 0.22, 0x92},
	})
	l.occlude = 0.99
	l.wetness = 0.16
	return l
}
