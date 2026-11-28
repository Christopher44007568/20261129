package impostor

import "math"

func OctEncode(n Vec3) (float64, float64) {
	n = n.Normalize()
	l1 := math.Abs(n.X) + math.Abs(n.Y) + math.Abs(n.Z)
	if l1 < 1e-12 {
		return 0.5, 0.5
	}
	x, y := n.X/l1, n.Y/l1
	if n.Z < 0 {
		ox := (1 - math.Abs(y)) * sign(x)
		oy := (1 - math.Abs(x)) * sign(y)
		x, y = ox, oy
	}
	return x*0.5 + 0.5, y*0.5 + 0.5
}

func OctDecode(u, v float64) Vec3 {
	x := u*2 - 1
	y := v*2 - 1
	z := 1 - math.Abs(x) - math.Abs(y)
	if z < 0 {
		ox := (1 - math.Abs(y)) * sign(x)
		oy := (1 - math.Abs(x)) * sign(y)
		x, y = ox, oy
	}
	return V3(x, y, z).Normalize()
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func encodeNormalByte(n Vec3) (byte, byte) {
	u, v := OctEncode(n)
	return byte(clamp(u*255+0.5, 0, 255)), byte(clamp(v*255+0.5, 0, 255))
}

func decodeNormalByte(u, v byte) Vec3 {
	return OctDecode(float64(u)/255, float64(v)/255)
}

func packMaterial(roughness, specular, metallic float64) byte {
	r := uint8(clamp(roughness*15+0.5, 0, 15))
	s := uint8(clamp(specular*7+0.5, 0, 7))
	m := uint8(0)
	if metallic >= 0.5 {
		m = 1
	}
	return r | s<<4 | m<<7
}

func unpackMaterial(p byte) (roughness, specular, metallic float64) {
	roughness = float64(p&15) / 15
	specular = float64((p>>4)&7) / 7
	metallic = 0
	if p&(1<<7) != 0 {
		metallic = 1
	}
	return
}

func computeSDF(coverage []uint8, w, h int) []float32 {
	const big = 1e9
	inside := make([]bool, len(coverage))
	dist := make([]float32, len(coverage))
	for i, c := range coverage {
		inside[i] = c >= 128
		dist[i] = big
	}
	isEdge := func(x, y int) bool {
		i := y*w + x
		v := inside[i]
		if x > 0 && inside[i-1] != v {
			return true
		}
		if x+1 < w && inside[i+1] != v {
			return true
		}
		if y > 0 && inside[i-w] != v {
			return true
		}
		if y+1 < h && inside[i+w] != v {
			return true
		}
		return false
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if isEdge(x, y) {
				dist[y*w+x] = 0
			}
		}
	}
	const diagonal = 1.41421356
	relax := func(i int, p float64) {
		if p < float64(dist[i]) {
			dist[i] = float32(p)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if x > 0 {
				relax(i, float64(dist[i-1])+1)
			}
			if y > 0 {
				relax(i, float64(dist[i-w])+1)
				if x > 0 {
					relax(i, float64(dist[i-w-1])+diagonal)
				}
				if x+1 < w {
					relax(i, float64(dist[i-w+1])+diagonal)
				}
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			i := y*w + x
			if x+1 < w {
				relax(i, float64(dist[i+1])+1)
			}
			if y+1 < h {
				relax(i, float64(dist[i+w])+1)
				if x > 0 {
					relax(i, float64(dist[i+w-1])+diagonal)
				}
				if x+1 < w {
					relax(i, float64(dist[i+w+1])+diagonal)
				}
			}
		}
	}
	sdf := make([]float32, len(coverage))
	for i, c := range coverage {
		d := dist[i]
		switch {
		case c > 0 && c < 255:
			sdf[i] = float32(c)/255 - 0.5
		case inside[i]:
			sdf[i] = d + 0.5
		default:
			sdf[i] = -d - 0.5
		}
	}
	return sdf
}
