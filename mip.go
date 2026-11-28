package main

type mipLevel struct {
	w, h int
	pix  []float64
}

func buildMipChain(src *surface) []*mipLevel {
	levels := []*mipLevel{{
		w:   src.w,
		h:   src.h,
		pix: append([]float64(nil), src.pix...),
	}}
	for levels[len(levels)-1].w > 32 && levels[len(levels)-1].h > 18 {
		levels = append(levels, halveMip(levels[len(levels)-1]))
	}
	return levels
}

func halveMip(src *mipLevel) *mipLevel {
	dst := &mipLevel{w: maxInt(1, src.w/2), h: maxInt(1, src.h/2)}
	dst.pix = make([]float64, dst.w*dst.h*3)
	for y := 0; y < dst.h; y++ {
		y0 := y * 2
		y1 := minInt(src.h, y0+2)
		for x := 0; x < dst.w; x++ {
			x0 := x * 2
			x1 := minInt(src.w, x0+2)
			var c RGB
			var weight float64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					i := (sy*src.w + sx) * 3
					w := 1.0
					c.R += src.pix[i] * w
					c.G += src.pix[i+1] * w
					c.B += src.pix[i+2] * w
					weight += w
				}
			}
			if weight == 0 {
				continue
			}
			i := (y*dst.w + x) * 3
			dst.pix[i] = c.R / weight
			dst.pix[i+1] = c.G / weight
			dst.pix[i+2] = c.B / weight
		}
	}
	return dst
}

func levelNearWidth(levels []*mipLevel, width int) *mipLevel {
	best := levels[0]
	bestDelta := absInt(best.w - width)
	for _, level := range levels[1:] {
		delta := absInt(level.w - width)
		if delta < bestDelta {
			best = level
			bestDelta = delta
		}
	}
	return best
}

func sampleMip(level *mipLevel, u, v float64) RGB {
	u = clamp(u, 0, float64(level.w)-1)
	v = clamp(v, 0, float64(level.h)-1)
	x0 := int(u)
	y0 := int(v)
	x1 := minInt(level.w-1, x0+1)
	y1 := minInt(level.h-1, y0+1)
	fx := u - float64(x0)
	fy := v - float64(y0)
	c00 := mipAt(level, x0, y0)
	c10 := mipAt(level, x1, y0)
	c01 := mipAt(level, x0, y1)
	c11 := mipAt(level, x1, y1)
	top := c00.mix(c10, fx)
	bottom := c01.mix(c11, fx)
	return top.mix(bottom, fy)
}

func mipAt(level *mipLevel, x, y int) RGB {
	i := (y*level.w + x) * 3
	return RGB{level.pix[i], level.pix[i+1], level.pix[i+2]}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
