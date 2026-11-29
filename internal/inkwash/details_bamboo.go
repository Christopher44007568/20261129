package inkwash

import "math"

func rockBamboo(w, h int, x, y, s func(float64) float64) *layer {
	strokes := []brushStroke{
		{ink: 0.78, dry: 0.24, seed: 0xc01, points: []brushPoint{
			{x(63), y(885), s(10)}, {x(79), y(760), s(8.5)}, {x(91), y(635), s(7.5)},
			{x(105), y(510), s(6.8)}, {x(124), y(390), s(5.8)}, {x(148), y(276), s(4.4)},
			{x(166), y(188), s(2.3)},
		}},
		{ink: 0.64, dry: 0.31, seed: 0xc02, points: []brushPoint{
			{x(154), y(862), s(6.2)}, {x(177), y(744), s(5.2)}, {x(197), y(628), s(4.1)},
			{x(223), y(522), s(3.3)}, {x(246), y(436), s(2.0)},
		}},
	}
	branches := []struct {
		x0, y0, x1, y1, width float64
		seed                  uint64
	}{
		{105, 510, 236, 453, 2.8, 0xd01},
		{124, 390, 264, 340, 2.5, 0xd02},
		{148, 276, 280, 238, 2.0, 0xd03},
		{91, 635, 208, 597, 2.6, 0xd04},
		{223, 522, 335, 485, 1.9, 0xd05},
	}
	for _, b := range branches {
		strokes = append(strokes, brushStroke{ink: 0.59, dry: 0.38, seed: b.seed, points: []brushPoint{
			{x(b.x0), y(b.y0), s(b.width)},
			{x((b.x0 + b.x1) * 0.5), y((b.y0+b.y1)*0.5 - 4), s(b.width * 0.72)},
			{x(b.x1), y(b.y1), s(b.width * 0.25)},
		}})
	}
	n := &noise{seed: 0xcafe}
	leaves := [][3]float64{
		{226, 450, -0.25}, {249, 445, 0.15}, {272, 447, 0.55}, {294, 458, 0.92},
		{258, 331, -0.18}, {283, 326, 0.20}, {307, 333, 0.58}, {326, 347, 0.88},
		{272, 231, -0.24}, {296, 226, 0.14}, {320, 232, 0.48}, {340, 244, 0.78},
		{210, 588, -0.10}, {235, 579, 0.20}, {262, 584, 0.48}, {286, 596, 0.75},
		{328, 477, -0.10}, {351, 473, 0.24}, {373, 481, 0.55}, {394, 495, 0.82},
	}
	for i, leaf := range leaves {
		angle := leaf[2] + (n.value(float64(i)*1.7, 3.2)-0.5)*0.15
		length := 32 + 18*n.value(float64(i)*2.1, 7.3)
		cx, cy := x(leaf[0]), y(leaf[1])
		dx, dy := math.Cos(angle)*length*s(1), math.Sin(angle)*length*s(0.55)
		strokes = append(strokes, brushStroke{
			ink: 0.72, dry: 0.31, seed: 0xe00 + uint64(i),
			points: []brushPoint{
				{cx - dx*0.18, cy - dy*0.18, s(7)},
				{cx + dx*0.45, cy + dy*0.45 - s(2), s(3.2)},
				{cx + dx, cy + dy, s(0.35)},
			},
		})
	}
	l := makeStrokes(w, h, 0xc0c0, 0.93, strokes)
	l.occlude = 0
	l.wetness = 0.10
	l.inkScale = 1.02
	return l
}
