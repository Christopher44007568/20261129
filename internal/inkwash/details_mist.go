package inkwash

func mistBoat(w, h int, cx, cy, scale float64) *layer {
	strokes := []brushStroke{
		{ink: 0.62, dry: 0.22, seed: 0xd11, points: []brushPoint{
			{cx - 45*scale, cy, 4.0 * scale}, {cx - 16*scale, cy + 10*scale, 5.6 * scale},
			{cx + 18*scale, cy + 9*scale, 5.0 * scale}, {cx + 50*scale, cy - 5*scale, 3.4 * scale},
		}},
		{ink: 0.58, dry: 0.30, seed: 0xd12, points: []brushPoint{
			{cx - 12*scale, cy + 3*scale, 2.8 * scale}, {cx - 8*scale, cy - 27*scale, 2.3 * scale},
			{cx + 17*scale, cy - 23*scale, 1.8 * scale}, {cx + 22*scale, cy + 2*scale, 2.4 * scale},
		}},
		{ink: 0.46, dry: 0.42, seed: 0xd13, points: []brushPoint{
			{cx + 20*scale, cy - 28*scale, 1.7 * scale}, {cx + 58*scale, cy + 17*scale, 1.2 * scale},
		}},
		{ink: 0.39, dry: 0.48, seed: 0xd14, points: []brushPoint{
			{cx - 12*scale, cy + 15*scale, 1.2 * scale}, {cx - 40*scale, cy + 25*scale, 0.5 * scale},
		}},
	}
	l := makeStrokes(w, h, 0xd1d1, 0.64, strokes)
	l.occlude = 0
	l.wetness = 0.16
	l.inkScale = 0.92
	return l
}

func mistReeds(w, h int, x, y func(float64) float64) *layer {
	scale := scaleFn(w, h)
	strokes := make([]brushStroke, 0, 14)
	n := &noise{seed: 0xd2d2}
	for i := 0; i < 12; i++ {
		baseX := 430 + float64(i*15)
		baseY := 1005 - float64((i*31)%22)
		height := 185 + 145*n.value(float64(i)*2.7, 1.3)
		lean := -34 + 68*n.value(float64(i)*1.3, 8.1)
		tipX := baseX + lean
		tipY := baseY - height
		strokes = append(strokes, brushStroke{
			ink: 0.52 + 0.12*n.value(float64(i), 2.0), dry: 0.46, seed: 0xd20 + uint64(i),
			points: []brushPoint{
				{x(baseX), y(baseY), scale(2.8)},
				{x(baseX + lean*0.35), y(baseY - height*0.55), scale(1.8)},
				{x(tipX), y(tipY), scale(0.45)},
			},
		})
		strokes = append(strokes, brushStroke{
			ink: 0.48, dry: 0.22, seed: 0xd40 + uint64(i),
			points: []brushPoint{
				{x(tipX - lean*0.025), y(tipY + 1), scale(3.7)},
				{x(tipX - lean*0.055), y(tipY - 15 - 5*n.value(float64(i), 4.9)), scale(2.5)},
			},
		})
		if i%3 == 0 {
			dir := -1.0
			if i%2 == 0 {
				dir = 1.0
			}
			startX := baseX + lean*0.72
			startY := baseY - height*0.69
			endX := startX + dir*(20+12*n.value(float64(i)*2.1, 5.3))
			endY := startY + 48 + 25*n.value(float64(i)*1.7, 4.1)
			strokes = append(strokes, brushStroke{
				ink: 0.42, dry: 0.54, seed: 0xd50 + uint64(i),
				points: []brushPoint{
					{x(startX), y(startY), scale(1.5)}, {x(endX), y(endY), scale(0.3)},
				},
			})
		}
	}
	l := makeStrokes(w, h, 0xd2d2, 0.82, strokes)
	l.occlude = 0
	l.wetness = 0.08
	l.inkScale = 0.85
	return l
}

func mistBirds(w, h int, x, y func(float64) float64) *layer {
	scale := scaleFn(w, h)
	strokes := make([]brushStroke, 0, 4)
	for i, p := range [][3]float64{{1085, 245, 18}, {1130, 226, 14}, {1170, 251, 11}} {
		cx, cy, size := x(p[0]), y(p[1]), scale(p[2])
		strokes = append(strokes, brushStroke{
			ink: 0.40, dry: 0.30, seed: 0xd30 + uint64(i),
			points: []brushPoint{
				{cx - size, cy - size*0.2, scale(1.1)}, {cx, cy, scale(1.4)},
				{cx + size, cy - size*0.25, scale(0.9)},
			},
		})
	}
	l := makeStrokes(w, h, 0xd3d3, 0.40, strokes)
	l.occlude = 0
	l.inkScale = 0.72
	return l
}
