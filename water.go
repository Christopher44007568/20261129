package main

import (
	"image"
	"math/rand"
)

// paintRain draws downward flow tracks. Each track is clipped to the face
// where it starts, so a streak on a wall cannot slide onto another surface.
func paintRain(img *image.RGBA, s *Surface, rng *rand.Rand, wet []float64, sc *Scene) {
	dir := normalize(sc.RainDir)
	for k := 0; k < sc.RainCount; k++ {
		fid, start := pickWetPixel(s, rng, wet, sc)
		if fid == 0 {
			continue
		}
		length := 55 + rng.Float64()*150
		jitter := 0.12 + rng.Float64()*0.1
		pos := start
		steps := int(length / 3)
		angle := atan2(dir.Y, dir.X)
		for t := 0; t < steps; t++ {
			angle += (rng.Float64() - 0.5) * jitter
			nx := pos.X + cosf(angle)*2
			ny := pos.Y + sinf(angle)*2
			drawRainSegment(img, s, wet, pos, Pt{nx, ny}, fid, sc, k)
			pos = Pt{nx, ny}
			if s.FaceAt(int(nx), int(ny)) != fid {
				break
			}
		}
	}
}

func drawRainSegment(img *image.RGBA, s *Surface, wet []float64, a, b Pt, fid int, sc *Scene, seed int) {
	dx, dy := b.X-a.X, b.Y-a.Y
	steps := int(maxf(absf(dx), absf(dy))) + 1
	width := 1
	if seed%7 == 0 {
		width = 2
	}
	for t := 0; t <= steps; t++ {
		u := float64(t) / float64(steps)
		px := int(a.X + dx*u)
		py := int(a.Y + dy*u)
		for oy := -1; oy <= 1; oy++ {
			for ox := -1; ox <= 1; ox++ {
				x, y := px+ox, py+oy
				if x < 0 || y < 0 || x >= sc.W || y >= sc.H {
					continue
				}
				i := s.idx(x, y)
				if s.face[i] != fid {
					continue
				}
				d := distToSegment(float64(x)+0.5, float64(y)+0.5, a, b)
				cover := clamp01(1.2 - d)
				if cover <= 0.01 {
					continue
				}
				w := clamp01(wet[i] + 0.25)
				tint := rgb{0.32, 0.39, 0.47}.scaled(1 - w*0.25)
				alpha := cover * (0.1 + w*0.26) * sc.RainStrength
				if width > 1 {
					alpha *= 1.2
				}
				setRGB(img, x, y, blend(getRGB(img, x, y), tint, alpha))
			}
		}
	}
}

// paintPuddles fills low, low-noise basins on near-horizontal faces with a
// glossy shallow-water tint and a faint sky highlight.
func paintPuddles(img *image.RGBA, s *Surface, nz *valueNoise, wet []float64, sc *Scene) {
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			i := s.idx(x, y)
			fid := s.face[i]
			if fid == 0 {
				continue
			}
			face := s.faces[fid]
			if face.Slope > 12 {
				continue
			}
			w := wet[i]
			if w < 0.58 {
				continue
			}
			fx, fy := float64(x), float64(y)
			glint := nz.at(fx*0.25+40, fy*0.25)
			water := rgb{0.14 + glint*0.12, 0.19 + glint*0.11, 0.25 + glint*0.14}
			alpha := clamp01((w-0.55)/0.45) * 0.78
			setRGB(img, x, y, blend(getRGB(img, x, y), water, alpha))
		}
	}
}

func pickWetPixel(s *Surface, rng *rand.Rand, wet []float64, sc *Scene) (int, Pt) {
	for tries := 0; tries < 1200; tries++ {
		x := rng.Intn(sc.W)
		y := rng.Intn(sc.H)
		fid := s.FaceAt(x, y)
		if fid > 0 && wet[s.idx(x, y)] > 0.12 {
			return fid, Pt{float64(x), float64(y)}
		}
	}
	return 0, Pt{}
}

func normalize(p Pt) Pt {
	l := maxf(1e-9, sqrtf(p.X*p.X+p.Y*p.Y))
	return Pt{p.X / l, p.Y / l}
}
