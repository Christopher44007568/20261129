package inkwash

import "math"

func makeFogBand(w, h int, seed uint64, depth, top, bottom, strength float64) *layer {
	mask := newField(w, h)
	ink := newField(w, h)
	n := &noise{seed: seed}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			nx := float64(x) / float64(w)
			ceiling := top + 24*math.Sin(nx*9.2+1.7) + 34*(n.value(nx*4.3, 1.7)-0.5)
			floor := bottom + 18*math.Sin(nx*6.1-0.4)
			up := smoothstep(ceiling-60, ceiling+18, float64(y))
			down := 1 - smoothstep(floor-55, floor+25, float64(y))
			breakup := 0.68 + 0.32*n.fbm(float64(x)*0.004+2.2, float64(y)*0.012-1.8, 4, 2.05, 0.54)
			cov := up * down * breakup * strength
			if cov <= 0.002 {
				continue
			}
			i := y*w + x
			mask.p[i] = float32(clamp01(cov))
			wash := 0.025 * strength * smoothstep(0.25, 0.85, n.fbm(float64(x)*0.006, float64(y)*0.03, 4, 2.1, 0.55))
			ink.p[i] = float32(wash * cov)
		}
	}
	l := defaultLayer("fog", mask, ink, depth)
	l.seed = seed
	l.occlude = 0.98
	l.edgeStrength = 0
	l.wetness = 0
	l.inkScale = 0.42
	return l
}

func makeAtmosphere(w, h int, seed uint64, depth, tone float64) *layer {
	mask := newField(w, h)
	ink := newField(w, h)
	n := &noise{seed: seed}
	for i := range mask.p {
		mask.p[i] = 1
	}
	for y := 0; y < h; y++ {
		ny := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			nx := float64(x) / float64(w)
			cloud := n.fbm(nx*3.6+1.7, ny*4.4-2.1, 5, 2.03, 0.54)
			value := tone * smoothstep(0.38, 0.78, cloud) * (1 - 0.72*smoothstep(0.48, 0.92, ny))
			ink.p[y*w+x] = float32(value)
		}
	}
	l := defaultLayer("atmosphere", mask, ink, depth)
	l.seed = seed
	l.occlude = 0
	l.edgeStrength = 0
	l.wetness = 0.25
	l.inkScale = 0.45
	return l
}
