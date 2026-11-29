package inkwash

import "math"

type layer struct {
	name         string
	depth        float64
	mask         *field
	ink          *field
	occlude      float64
	edgeStrength float64
	edgeWidth    float64
	wetness      float64
	inkScale     float64
	pigment      [3]float64
	seed         uint64
}

func (l *layer) cloneInk() *field {
	c := newField(l.ink.w, l.ink.h)
	copy(c.p, l.ink.p)
	return c
}

func (l *layer) prepare() {
	if l.mask == nil || l.ink == nil {
		return
	}
	base := l.cloneInk()
	if l.edgeStrength > 0 {
		dist := distanceToMask(l.mask)
		n := &noise{seed: l.seed}
		for y := 0; y < dist.h; y++ {
			for x := 0; x < dist.w; x++ {
				i := y*dist.w + x
				if l.mask.p[i] <= 0.05 {
					continue
				}
				d := float64(dist.p[i])
				line := math.Exp(-d / math.Max(0.7, l.edgeWidth))
				mod := 0.72 + 0.46*n.fbm(float64(x)*0.034, float64(y)*0.046, 4, 2.1, 0.52)
				mod *= 0.88 + 0.20*n.value(float64(x)*0.17, float64(y)*0.12)
				base.p[i] += float32(line * l.edgeStrength * mod)
			}
		}
	}

	blurred := base
	if l.wetness > 0 {
		passes := 2 + int(math.Round(l.wetness*5))
		blurred = permeate(base, l.mask, passes)
	}
	out := newField(base.w, base.h)
	t := l.wetness * 0.70
	rim := l.edgeStrength * 0.10
	for i := range out.p {
		m := l.mask.p[i]
		if m <= 0 {
			continue
		}
		v := mix(float64(base.p[i]), float64(blurred.p[i]), t)
		if rim > 0 && v < rim {
			v += rim * (1 - v/rim) * 0.35
		}
		out.p[i] = float32(clamp01(v) * float64(m))
	}
	l.ink = out
}

func permeate(src, mask *field, passes int) *field {
	a := newField(src.w, src.h)
	copy(a.p, src.p)
	b := newField(src.w, src.h)
	for pass := 0; pass < passes; pass++ {
		for y := 0; y < src.h; y++ {
			for x := 0; x < src.w; x++ {
				i := y*src.w + x
				if mask.p[i] <= 0.05 {
					b.p[i] = 0
					continue
				}
				sum, weight := float64(a.p[i])*0.46, 0.46
				for _, o := range [][3]float64{
					{-1, 0, 0.14}, {1, 0, 0.14}, {0, -1, 0.14}, {0, 1, 0.14},
					{-1, -1, 0.05}, {1, -1, 0.05}, {-1, 1, 0.05}, {1, 1, 0.05},
				} {
					nx, ny := x+int(o[0]), y+int(o[1])
					if nx < 0 || ny < 0 || nx >= src.w || ny >= src.h {
						continue
					}
					j := ny*src.w + nx
					if mask.p[j] <= 0.05 {
						continue
					}
					sum += float64(a.p[j]) * o[2]
					weight += o[2]
				}
				v := sum / weight
				b.p[i] = float32(v * float64(mask.p[i]))
			}
		}
		a, b = b, a
	}
	return a
}

func (l *layer) composite(canvas []float32, p *paperSheet) {
	if l.mask == nil || l.ink == nil {
		return
	}
	for i := range l.mask.p {
		mask := float64(l.mask.p[i])
		if mask <= 0.0001 {
			continue
		}
		cov := mask * l.occlude
		pr, pg, pb := p.rgbAt(i)
		if cov > 0.001 {
			// Each depth plane settles onto its own paper, preventing a near
			// object's wash from optically mixing with the plane behind it.
			canvas[i*3] = float32(mix(float64(canvas[i*3]), float64(pr), cov))
			canvas[i*3+1] = float32(mix(float64(canvas[i*3+1]), float64(pg), cov))
			canvas[i*3+2] = float32(mix(float64(canvas[i*3+2]), float64(pb), cov))
		}
		ink := float64(l.ink.p[i])
		if ink <= 0.0001 {
			continue
		}
		alpha := ink * l.inkScale * (0.82 + 0.34*float64(p.absorb[i]))
		alpha = clamp01(alpha)
		if alpha <= 0.0001 {
			continue
		}
		canvas[i*3] = float32(mix(float64(canvas[i*3]), l.pigment[0], alpha))
		canvas[i*3+1] = float32(mix(float64(canvas[i*3+1]), l.pigment[1], alpha))
		canvas[i*3+2] = float32(mix(float64(canvas[i*3+2]), l.pigment[2], alpha))
	}
}

func depthPigment(depth float64) [3]float64 {
	d := clamp01(depth)
	return [3]float64{
		mix(0.25, 0.075, d),
		mix(0.27, 0.078, d),
		mix(0.29, 0.070, d),
	}
}

func defaultLayer(name string, mask *field, ink *field, depth float64) *layer {
	return &layer{
		name:         name,
		depth:        depth,
		mask:         mask,
		ink:          ink,
		occlude:      0.96,
		edgeStrength: 0.24 + 0.44*depth,
		edgeWidth:    1.25 + 1.35*depth,
		wetness:      0.38,
		inkScale:     0.70 + 0.24*depth,
		pigment:      depthPigment(depth),
	}
}
