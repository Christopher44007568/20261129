package inkwash

import "math"

type brushPoint struct {
	x, y, width float64
}

type brushStroke struct {
	points []brushPoint
	ink    float64
	dry    float64
	seed   uint64
}

func makeStrokes(w, h int, seed uint64, depth float64, strokes []brushStroke) *layer {
	mask := newField(w, h)
	ink := newField(w, h)
	n := &noise{seed: seed}
	for si, s := range strokes {
		if len(s.points) == 0 {
			continue
		}
		sn := &noise{seed: s.seed + uint64(si)*131}
		if len(s.points) == 1 {
			stampBrush(mask, ink, n, sn, s, s.points[0].x, s.points[0].y, s.points[0].width, 1)
			continue
		}
		total := 0.0
		for j := 1; j < len(s.points); j++ {
			total += math.Hypot(s.points[j].x-s.points[j-1].x, s.points[j].y-s.points[j-1].y)
		}
		done := 0.0
		for j := 1; j < len(s.points); j++ {
			a, b := s.points[j-1], s.points[j]
			seg := math.Hypot(b.x-a.x, b.y-a.y)
			steps := int(math.Ceil(seg / 0.55))
			for k := 0; k < steps; k++ {
				t := (float64(k) + 0.5) / float64(steps)
				dist := done + seg*t
				u := 1.0
				if total > 0 {
					u = dist / total
				}
				pressure := 0.76 + 0.24*math.Sin(math.Pi*clamp01(u))
				x := mix(a.x, b.x, t)
				y := mix(a.y, b.y, t)
				width := mix(a.width, b.width, t) * pressure
				stampBrush(mask, ink, n, sn, s, x, y, width, pressure)
			}
			done += seg
		}
	}
	l := defaultLayer("strokes", mask, ink, depth)
	l.seed = seed
	l.occlude = 0.04
	l.edgeStrength = 0
	l.wetness = 0.18
	l.inkScale = 0.94
	return l
}

func stampBrush(mask, ink *field, n, sn *noise, s brushStroke, cx, cy, width, pressure float64) {
	radius := math.Max(0.65, width*0.5)
	x0 := int(math.Floor(cx - radius - 1))
	x1 := int(math.Ceil(cx + radius + 1))
	y0 := int(math.Floor(cy - radius - 1))
	y1 := int(math.Ceil(cy + radius + 1))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= mask.w {
		x1 = mask.w - 1
	}
	if y1 >= mask.h {
		y1 = mask.h - 1
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			aa := smoothstep(radius+0.9, radius-0.9, d)
			if aa <= 0.001 {
				continue
			}
			i := y*mask.w + x
			wetEdge := 0.78 + 0.22*smoothstep(radius*0.35, radius, d)
			cover := aa * pressure * wetEdge
			if cover > float64(mask.p[i]) {
				mask.p[i] = float32(clamp01(cover))
			}
			grain := 0.58 + 0.48*sn.fbm(float64(x)*0.11, float64(y)*0.09, 3, 2.07, 0.55)
			fiber := sn.value(float64(x)*0.03, float64(y)*0.5)
			streak := 0.80 + 0.28*fiber
			dry := s.dry * (1 - smoothstep(0.34, 0.76, n.value(float64(x)*0.14, float64(y)*0.21)))
			value := aa * pressure * s.ink * grain * streak * (1 - 0.72*dry)
			if value > float64(ink.p[i]) {
				ink.p[i] = float32(clamp01(value))
			}
		}
	}
}
