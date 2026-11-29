package inkwash

import "math"

const bigDistance = float32(1e9)

type field struct {
	w, h int
	p    []float32
}

func newField(w, h int) *field {
	return &field{w: w, h: h, p: make([]float32, w*h)}
}

func (f *field) at(x, y int) float32 {
	return f.p[y*f.w+x]
}

func (f *field) set(x, y int, v float32) {
	f.p[y*f.w+x] = v
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp01((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

func mix(a, b, t float64) float64 {
	return a + (b-a)*t
}

func distanceToMask(mask *field) *field {
	d := newField(mask.w, mask.h)
	const outside = 0.15
	for y := 0; y < d.h; y++ {
		for x := 0; x < d.w; x++ {
			i := y*d.w + x
			if mask.p[i] <= outside {
				d.p[i] = 0
				continue
			}
			d.p[i] = bigDistance
			onEdge := false
			for _, n := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nx, ny := x+n[0], y+n[1]
				if nx < 0 || ny < 0 || nx >= d.w || ny >= d.h {
					continue
				}
				if mask.p[ny*d.w+nx] <= outside {
					onEdge = true
					break
				}
			}
			if onEdge {
				d.p[i] = 0
			}
		}
	}

	for y := 0; y < d.h; y++ {
		for x := 0; x < d.w; x++ {
			i := y*d.w + x
			if d.p[i] == 0 {
				continue
			}
			if x > 0 && mask.p[i-1] > outside {
				d.p[i] = minf(d.p[i], d.p[i-1]+1)
			}
			if y > 0 && mask.p[i-d.w] > outside {
				d.p[i] = minf(d.p[i], d.p[i-d.w]+1)
			}
			if x > 0 && y > 0 && mask.p[i-d.w-1] > outside {
				d.p[i] = minf(d.p[i], d.p[i-d.w-1]+1.414)
			}
			if x+1 < d.w && y > 0 && mask.p[i-d.w+1] > outside {
				d.p[i] = minf(d.p[i], d.p[i-d.w+1]+1.414)
			}
		}
	}
	for y := d.h - 1; y >= 0; y-- {
		for x := d.w - 1; x >= 0; x-- {
			i := y*d.w + x
			if d.p[i] == 0 {
				continue
			}
			if x+1 < d.w && mask.p[i+1] > outside {
				d.p[i] = minf(d.p[i], d.p[i+1]+1)
			}
			if y+1 < d.h && mask.p[i+d.w] > outside {
				d.p[i] = minf(d.p[i], d.p[i+d.w]+1)
			}
			if x+1 < d.w && y+1 < d.h && mask.p[i+d.w+1] > outside {
				d.p[i] = minf(d.p[i], d.p[i+d.w+1]+1.414)
			}
			if x > 0 && y+1 < d.h && mask.p[i+d.w-1] > outside {
				d.p[i] = minf(d.p[i], d.p[i+d.w-1]+1.414)
			}
		}
	}
	return d
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func gaussian(x, center, width float64) float64 {
	if width <= 0 {
		return 0
	}
	z := (x - center) / width
	return math.Exp(-0.5 * z * z)
}
