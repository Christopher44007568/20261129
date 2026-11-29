package inkwash

import "math"

type peak struct {
	x, y, width, height, power float64
}

func mountainRidge(baseY float64, peaks []peak, n *noise, detail float64) func(float64) float64 {
	return func(x float64) float64 {
		y := baseY
		for _, p := range peaks {
			d := math.Abs(x-p.x) / p.width
			if d < 5 {
				power := p.power
				if power <= 0 {
					power = 2
				}
				y -= p.height * math.Exp(-math.Pow(d, power))
			}
		}
		y += (fbm1(n, x*0.0032, 4) - 0.5) * detail
		y += (n.ridged(x*0.0085+3.1, 0.73, 4) - 0.46) * detail * 1.20
		y += (fbm1(n, x*0.021, 3) - 0.5) * detail * 0.32
		return y
	}
}

func makeMountain(w, h int, seed uint64, depth, baseY, tone, detail float64, peaks []peak) *layer {
	mask := newField(w, h)
	ink := newField(w, h)
	n := &noise{seed: seed}
	ridge := mountainRidge(baseY, peaks, n, detail)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := ridge(float64(x))
			d := float64(y) - r
			if d < -2 {
				continue
			}
			i := y*w + x
			cov := smoothstep(-0.8, 1.2, d)
			if cov <= 0.001 {
				continue
			}
			mask.p[i] = float32(cov)
			inner := math.Max(0, d)
			wx, wy := n.warp(float64(x)*0.010, float64(y)*0.017, 2.4)
			texture := n.fbm(wx, wy, 5, 2.04, 0.53)
			strata := n.fbm(float64(x)*0.054, float64(y)*0.0065, 3, 2.2, 0.56)
			brush := n.fbm(float64(x)*0.105, float64(y)*0.0042, 3, 2.1, 0.55)
			fiber := n.value(float64(x)*0.12, float64(y)*0.025)
			body := smoothstep(0, 34, inner)
			dry := smoothstep(0.20, 0.68, texture)
			value := tone * (0.26 + 0.45*body + 0.30*dry)
			value *= 0.60 + 0.47*strata + 0.09*fiber
			value *= 0.86 + 0.22*brush
			slope := (ridge(float64(x)+9) - ridge(float64(x)-9)) / 18
			shadow := clamp01(0.50 - slope*0.62)
			value *= 0.82 + 0.30*shadow
			value += tone * 0.54 * math.Exp(-inner/52)
			// A pale paper gap low in the mountain keeps the base breathing.
			value *= 1 - 0.20*smoothstep(float64(h)*0.72, float64(h)*0.98, float64(y))
			ink.p[i] = float32(clamp01(value) * cov)
		}
	}
	l := defaultLayer("mountain", mask, ink, depth)
	l.seed = seed
	l.wetness = 0.30 + 0.12*depth
	l.edgeStrength = 0.30 + 0.44*depth
	l.edgeWidth = 1.10 + 0.85*depth
	l.inkScale = 0.72 + 0.28*depth
	return l
}

type rock struct {
	cx, cy, rx, ry, angle, rough float64
	seed                         uint64
}

type facetedRock struct {
	rock
	profile []float64
}

func rockSignedDistance(x, y float64, r facetedRock) float64 {
	c, s := math.Cos(r.angle), math.Sin(r.angle)
	dx, dy := x-r.cx, y-r.cy
	u := (dx*c + dy*s) / math.Max(1, r.rx)
	v := (-dx*s + dy*c) / math.Max(1, r.ry)
	radius := math.Hypot(u, v)
	theta := math.Atan2(v, u)
	edge := 1.0
	if len(r.profile) > 1 {
		u := (theta + math.Pi) / (2 * math.Pi) * float64(len(r.profile))
		i := int(math.Floor(u)) % len(r.profile)
		j := (i + 1) % len(r.profile)
		f := u - math.Floor(u)
		edge = mix(r.profile[i], r.profile[j], f)
	}
	n := &noise{seed: r.seed ^ 0x9e3779b97f4a7c15}
	edge += r.rough * 0.14 * (n.value(math.Cos(theta)*4.3+3.1, math.Sin(theta)*4.3-2.3) - 0.5)
	return (radius/edge - 1) * math.Min(r.rx, r.ry)
}

func makeRocks(w, h int, seed uint64, depth, tone float64, rocks []rock) *layer {
	mask := newField(w, h)
	ink := newField(w, h)
	n := &noise{seed: seed}
	shapes := make([]facetedRock, len(rocks))
	for ri, r := range rocks {
		count := 8 + int(r.seed%4)
		shapes[ri].rock = r
		shapes[ri].profile = make([]float64, count)
		rn := &noise{seed: r.seed ^ 0x51ed270b}
		for i := range shapes[ri].profile {
			shapes[ri].profile[i] = 0.78 + 0.34*rn.hash(i*7, int(r.seed&0xffff))
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sd := math.Inf(1)
			for _, r := range shapes {
				sd = math.Min(sd, rockSignedDistance(float64(x), float64(y), r))
			}
			if sd > 1.5 {
				continue
			}
			i := y*w + x
			cov := smoothstep(-1.1, 1.1, -sd)
			if cov <= 0.001 {
				continue
			}
			mask.p[i] = float32(cov)
			inner := math.Max(0, -sd)
			wx, wy := n.warp(float64(x)*0.030, float64(y)*0.024, 0.9)
			grain := n.fbm(wx, wy, 5, 2.07, 0.55)
			facet := n.fbm(float64(x)*0.006, float64(y)*0.061, 3, 2.04, 0.54)
			stria := n.fbm(float64(x)*0.095, float64(y)*0.0058, 3, 2.08, 0.56)
			crackle := n.ridged(float64(x)*0.072+8.1, float64(y)*0.057-3.7, 4)
			body := smoothstep(0, 22, inner)
			value := tone * (0.38 + 0.41*body + 0.20*smoothstep(0.18, 0.78, grain))
			value *= 0.80 + 0.26*facet
			value *= 0.84 + 0.25*stria
			value += tone * 0.42 * smoothstep(0.83, 0.985, crackle) * body
			value += tone * 0.24 * math.Exp(-inner/38)
			ink.p[i] = float32(clamp01(value) * cov)
		}
	}
	l := defaultLayer("rocks", mask, ink, depth)
	l.seed = seed
	l.occlude = 0.985
	l.wetness = 0.14
	l.edgeStrength = 0.34 + 0.28*depth
	l.edgeWidth = 1.25 + 1.1*depth
	l.inkScale = 0.82 + 0.22*depth
	return l
}
