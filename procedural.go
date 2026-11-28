package main

import "math"

func fract(v float64) float64 {
	return v - math.Floor(v)
}

func hash2(x, y int) float64 {
	h := math.Sin(float64(x)*127.1+float64(y)*311.7) * 43758.5453123
	return fract(h)
}

func smooth(t float64) float64 {
	return t * t * (3 - 2*t)
}

func valueNoise(x, y float64) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	a := hash2(ix, iy)
	b := hash2(ix+1, iy)
	c := hash2(ix, iy+1)
	d := hash2(ix+1, iy+1)
	u, v := smooth(fx), smooth(fy)
	return (a + (b-a)*u) + ((c+(d-c)*u)-(a+(b-a)*u))*v
}

func fbm(x, y float64, octaves int) float64 {
	value, amplitude, total := 0.0, 0.5, 0.0
	for i := 0; i < octaves; i++ {
		value += valueNoise(x, y) * amplitude
		total += amplitude
		x = x*2.03 + 13.7
		y = y*2.01 + 7.3
		amplitude *= 0.5
	}
	value /= total
	return math.Max(0, math.Min(1, value*1.22-0.11))
}

func voronoi(x, y float64) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	best := 9.0
	for oy := -1; oy <= 1; oy++ {
		for ox := -1; ox <= 1; ox++ {
			gx, gy := ix+ox, iy+oy
			px := float64(ox) + hash2(gx, gy) - fx
			py := float64(oy) + hash2(gx+31, gy-17) - fy
			d := math.Sqrt(px*px + py*py)
			if d < best {
				best = d
			}
		}
	}
	return math.Max(0, math.Min(1, best*1.45))
}

func paletteFor(group string) [4]RGB {
	switch group {
	case "A":
		return [4]RGB{
			hexColor("#102f3a"),
			hexColor("#16746f"),
			hexColor("#4bbf9d"),
			hexColor("#f1e6c8"),
		}
	case "B":
		return [4]RGB{
			hexColor("#351b2f"),
			hexColor("#8d3c58"),
			hexColor("#dd8a5b"),
			hexColor("#fff0c7"),
		}
	case "C":
		return [4]RGB{
			hexColor("#1a2e4f"),
			hexColor("#35658f"),
			hexColor("#80b8ba"),
			hexColor("#f0d9b7"),
		}
	default:
		return [4]RGB{
			hexColor("#351f27"),
			hexColor("#7d4350"),
			hexColor("#c98a78"),
			hexColor("#ece2d5"),
		}
	}
}

func rampColor(group string, t float64) RGB {
	t = math.Max(0, math.Min(1, t)) * 3
	p := paletteFor(group)
	i := int(math.Floor(t))
	if i > 2 {
		i = 2
	}
	return p[i].Mix(p[i+1], t-float64(i))
}
