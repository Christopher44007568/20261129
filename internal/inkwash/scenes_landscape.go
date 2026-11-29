package inkwash

func landscapeScene(w, h int) scene {
	x := func(v float64) float64 { return v * float64(w) / 1600 }
	y := func(v float64) float64 { return v * float64(h) / 1000 }
	xw := func(v float64) float64 { return v * float64(w) / 1600 }
	yh := func(v float64) float64 { return v * float64(h) / 1000 }
	sv := func(v float64) float64 {
		return v * (float64(w)/1600 + float64(h)/1000) * 0.5
	}
	peaks := func(src []peak) []peak {
		out := make([]peak, len(src))
		for i, p := range src {
			out[i] = peak{x(p.x), y(p.y), xw(p.width), yh(p.height), p.power}
		}
		return out
	}

	layers := make([]*layer, 0, 14)
	layers = append(layers, makeAtmosphere(w, h, 0x7111, 0.02, 0.030))
	layers = append(layers, makeMountain(w, h, 0x1001, 0.10, y(655), 0.22, yh(36), peaks([]peak{
		{150, 280, 180, 280, 1.15}, {390, 280, 220, 365, 1.25}, {620, 430, 190, 235, 1.2},
		{790, 520, 130, 170, 1.3}, {940, 585, 150, 120, 1.6},
		{1200, 350, 250, 325, 1.2}, {1390, 265, 180, 390, 1.3}, {1510, 225, 180, 420, 1.2},
	})))
	layers = append(layers, makeMountain(w, h, 0x1002, 0.18, y(760), 0.27, yh(28), peaks([]peak{
		{80, 510, 245, 250, 1.25}, {320, 420, 270, 330, 1.2}, {500, 520, 150, 230, 1.3},
		{640, 600, 160, 170, 1.4}, {1070, 500, 310, 280, 1.25},
		{1290, 470, 160, 310, 1.25}, {1450, 430, 220, 340, 1.2},
	})))
	layers = append(layers, makeFogBand(w, h, 0x2001, 0.27, y(505), y(720), 0.74))
	layers = append(layers, makeMountain(w, h, 0x1003, 0.36, y(880), 0.43, yh(24), peaks([]peak{
		{-30, 570, 300, 330, 1.25}, {260, 410, 300, 460, 1.25}, {500, 610, 210, 290, 1.3},
	})))
	layers = append(layers, makeMountain(w, h, 0x1004, 0.41, y(910), 0.42, yh(23), peaks([]peak{
		{1180, 550, 300, 350, 1.25}, {1450, 390, 300, 490, 1.2}, {1660, 600, 240, 290, 1.3},
	})))
	layers = append(layers, makeFogBand(w, h, 0x2002, 0.49, y(660), y(890), 0.86))
	layers = append(layers, landscapeBoat(w, h, x(860), y(805), sv(1.0)))
	layers = append(layers, makeMountain(w, h, 0x1005, 0.67, y(1190), 0.70, yh(19), peaks([]peak{
		{40, 900, 490, 390, 1.15}, {330, 960, 310, 290, 1.3}, {560, 1020, 240, 145, 1.5},
	})))
	layers = append(layers, makeMountain(w, h, 0x1006, 0.70, y(1210), 0.68, yh(19), peaks([]peak{
		{1570, 920, 520, 400, 1.15}, {1250, 1010, 330, 260, 1.3}, {1060, 1060, 240, 125, 1.5},
	})))
	layers = append(layers, makeRocks(w, h, 0x3001, 0.84, 0.78, []rock{
		{x(115), y(950), xw(235), yh(112), -0.20, 0.19, 0x31},
		{x(300), y(986), xw(180), yh(88), 0.12, 0.22, 0x32},
		{x(1450), y(955), xw(275), yh(125), 0.14, 0.18, 0x33},
		{x(1280), y(1000), xw(180), yh(82), -0.10, 0.21, 0x34},
	}))
	layers = append(layers, landscapeBirds(w, h, x, y, sv))
	return scene{name: "landscape", seed: 0x1a2b3c, layers: layers}
}

func landscapeBoat(w, h int, cx, cy, scale float64) *layer {
	ink := 0.38
	hull := brushStroke{ink: ink, dry: 0.12, seed: 0x44, points: []brushPoint{
		{cx - 48*scale, cy, 3.2 * scale}, {cx - 20*scale, cy + 9*scale, 4.8 * scale},
		{cx + 20*scale, cy + 8*scale, 4.4 * scale}, {cx + 52*scale, cy - 3*scale, 3.0 * scale},
	}}
	cabin := brushStroke{ink: ink * 0.9, dry: 0.10, seed: 0x45, points: []brushPoint{
		{cx - 10*scale, cy + 2*scale, 2.4 * scale}, {cx - 7*scale, cy - 24*scale, 2.0 * scale},
		{cx + 15*scale, cy - 20*scale, 1.8 * scale}, {cx + 20*scale, cy + 2*scale, 2.2 * scale},
	}}
	oar := brushStroke{ink: ink * 0.75, dry: 0.35, seed: 0x46, points: []brushPoint{
		{cx + 21*scale, cy - 26*scale, 1.8 * scale}, {cx + 55*scale, cy + 14*scale, 1.5 * scale},
	}}
	return makeStrokes(w, h, 0x4444, 0.58, []brushStroke{hull, cabin, oar})
}

func landscapeBirds(w, h int, x, y, s func(float64) float64) *layer {
	strokes := make([]brushStroke, 0, 5)
	for i, p := range [][3]float64{{1110, 190, 20}, {1160, 171, 15}, {1204, 198, 12}, {1090, 222, 10}} {
		cx, cy, size := x(p[0]), y(p[1]), s(p[2])
		strokes = append(strokes, brushStroke{
			ink: 0.43, dry: 0.28, seed: 0x700 + uint64(i),
			points: []brushPoint{
				{cx - size, cy - size*0.20, s(1.2)}, {cx, cy, s(1.5)}, {cx + size, cy - size*0.25, s(1.0)},
			},
		})
	}
	l := makeStrokes(w, h, 0x7777, 0.43, strokes)
	l.occlude = 0
	l.wetness = 0.16
	l.inkScale = 0.72
	return l
}
