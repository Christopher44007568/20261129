package main

import (
	"image"
	"math/rand"
)

// paintCracks grows branching cracks independently on each face. The
// FaceAt check at every pixel guarantees crack color never crosses a
// geometric boundary or leaks into the sky/background.
func paintCracks(img *image.RGBA, s *Surface, nz *valueNoise, rng *rand.Rand, wet []float64, sc *Scene) {
	used := map[int]bool{}
	var ids []int
	for _, f := range sc.Faces {
		ids = append(ids, f.ID)
		used[f.ID] = false
	}
	for k := 0; k < sc.CrackSeeds; k++ {
		fid := ids[rng.Intn(len(ids))]
		used[fid] = true
		p := randomPixelInFace(s, fid, rng, sc)
		angle := rng.Float64() * math2Pi
		growCrack(img, s, rng, wet, p, angle, 1, rng.Intn(30)+34, sc, fid, 0)
	}
	// Guarantee every face carries at least one contained crack.
	for _, fid := range ids {
		if used[fid] {
			continue
		}
		p := randomPixelInFace(s, fid, rng, sc)
		growCrack(img, s, rng, wet, p, rng.Float64()*math2Pi, 1, 34, sc, fid, 0)
	}
}

func growCrack(img *image.RGBA, s *Surface, rng *rand.Rand, wet []float64, start Pt, angle float64, width, steps int, sc *Scene, fid, depth int) {
	pos := start
	for step := 0; step < steps; step++ {
		angle += (rng.Float64() - 0.5) * 0.42
		length := 2.4 + rng.Float64()*2.2
		nx := pos.X + cosf(angle)*length
		ny := pos.Y + sinf(angle)*length
		drawCrackSegment(img, s, wet, pos, Pt{nx, ny}, width, sc, fid)
		pos = Pt{nx, ny}

		// Stop when the walk reaches the geometry edge.
		if s.FaceAt(int(nx), int(ny)) != fid {
			break
		}
		if depth < 2 && rng.Float64() < 0.12 && steps-step > 14 {
			branch := angle + (rng.Float64()-0.5)*1.7
			growCrack(img, s, rng, wet, pos, branch, 1, steps-step-10, sc, fid, depth+1)
		}
	}
}

func drawCrackSegment(img *image.RGBA, s *Surface, wet []float64, a, b Pt, width int, sc *Scene, fid int) {
	dx, dy := b.X-a.X, b.Y-a.Y
	steps := int(maxf(absf(dx), absf(dy))) + 1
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
				alpha := clamp01(1.15-d) * 0.82
				if alpha <= 0.01 {
					continue
				}
				w := wet[i]
				crack := rgb{
					r: 0.12 - w*0.07,
					g: 0.1 - w*0.065,
					b: 0.08 - w*0.045,
				}
				setRGB(img, x, y, blend(getRGB(img, x, y), crack, alpha))
			}
		}
	}
}

func randomPixelInFace(s *Surface, fid int, rng *rand.Rand, sc *Scene) Pt {
	for tries := 0; tries < 4000; tries++ {
		x := rng.Intn(sc.W)
		y := rng.Intn(sc.H)
		if s.FaceAt(x, y) == fid {
			// Keep seed points away from boundaries so branches have room.
			if s.edge[s.idx(x, y)] > 26 {
				return Pt{float64(x), float64(y)}
			}
		}
	}
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			if s.FaceAt(x, y) == fid {
				return Pt{float64(x), float64(y)}
			}
		}
	}
	return Pt{0, 0}
}
