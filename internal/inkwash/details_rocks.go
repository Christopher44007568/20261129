package inkwash

import "math"

func rockCracks(w, h int, x, y, s func(float64) float64) *layer {
	strokes := make([]brushStroke, 0, 34)
	paths := [][][2]float64{
		{{420, 748}, {505, 723}, {580, 731}, {642, 698}},
		{{495, 805}, {575, 817}, {660, 793}},
		{{345, 862}, {410, 828}, {455, 782}},
		{{700, 735}, {758, 764}, {815, 752}},
		{{721, 832}, {781, 814}, {840, 831}},
		{{1285, 827}, {1360, 798}, {1445, 809}, {1515, 784}},
		{{1328, 900}, {1402, 878}, {1478, 892}},
		{{210, 942}, {290, 917}, {352, 925}},
	}
	for i, p := range paths {
		pts := make([]brushPoint, 0, len(p))
		for j, q := range p {
			width := s(4.0)
			if j == len(p)-1 {
				width = s(0.8)
			}
			pts = append(pts, brushPoint{x(q[0]), y(q[1]), width})
		}
		strokes = append(strokes, brushStroke{ink: 0.50, dry: 0.42, seed: 0xa00 + uint64(i), points: pts})
	}
	for i := 0; i < 26; i++ {
		cx := 360 + float64((i*173)%640)
		cy := 748 + float64((i*97)%190)
		strokes = append(strokes, brushStroke{
			ink: 0.28, dry: 0.55, seed: 0xb00 + uint64(i),
			points: []brushPoint{{x(cx), y(cy), s(3.0)}, {x(cx + 11), y(cy - 3), s(0.7)}},
		})
	}
	l := makeStrokes(w, h, 0xa0a0, 0.87, strokes)
	l.occlude = 0
	l.wetness = 0.12
	l.inkScale = 0.80
	return l
}

func foregroundGrass(w, h int, x, y, s func(float64) float64) *layer {
	n := &noise{seed: 0xf00d}
	strokes := make([]brushStroke, 0, 36)
	roots := [][3]float64{
		{330, 985, 150}, {465, 1005, 125}, {760, 1008, 175}, {930, 1000, 130},
		{1190, 1005, 120}, {1265, 975, 145}, {1510, 980, 115},
	}
	for ri, root := range roots {
		for j := 0; j < 5; j++ {
			angle := -1.58 + (n.value(float64(ri)*3.4, float64(j)*2.7)-0.5)*0.82
			length := root[2] * (0.55 + 0.60*n.value(float64(j)*4.1, float64(ri)*1.9))
			x0, y0 := x(root[0]), y(root[1])
			x1 := x0 + math.Cos(angle)*length*s(1.0)
			y1 := y0 + math.Sin(angle)*length*s(1.0)
			strokes = append(strokes, brushStroke{
				ink: 0.57 + 0.11*n.value(float64(ri), float64(j)), dry: 0.43,
				seed: 0xf10 + uint64(ri*9+j),
				points: []brushPoint{
					{x0, y0, s(3.4)},
					{x0 + (x1-x0)*0.54, y0 + (y1-y0)*0.54 - s(7), s(2.0)},
					{x1, y1, s(0.45)},
				},
			})
		}
	}
	l := makeStrokes(w, h, 0xf0f0, 0.95, strokes)
	l.occlude = 0
	l.wetness = 0.08
	l.inkScale = 0.95
	return l
}
