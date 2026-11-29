package main

import "math"

// Brush model: instead of thin per-pixel lines, strokes are short oriented
// marks with a real width. They are seeded on a world-anchored jittered grid,
// rasterized as capsules, and every sample is re-tested against the G-buffer
// so a stroke can never cross a face fold or leave the silhouette.
type strokeLayer struct {
	cell      float64 // output-pixel size of the seeding cell
	toneStart float64
	dashLen   float64 // output pixels
	width     float64 // output pixels
	alpha     float64
	seed      float64
	density   int // candidate marks per cell
}

func defaultLayers() []strokeLayer {
	return []strokeLayer{
		{cell: 12, toneStart: 0.96, dashLen: 9.0, width: 1.9, alpha: 0.7, seed: 13.1, density: 2},
		{cell: 10, toneStart: 0.80, dashLen: 7.0, width: 1.7, alpha: 0.66, seed: 29.7, density: 2},
		{cell: 9, toneStart: 0.60, dashLen: 5.5, width: 1.6, alpha: 0.62, seed: 47.3, density: 3},
	}
}

func materialCellScale(m Material) float64 {
	switch m {
	case MatGrass:
		return 1.35
	case MatFoliage:
		return 0.9
	case MatRoof:
		return 1.0
	case MatFence:
		return 0.75
	default:
		return 1.0
	}
}

func materialDashScale(m Material) float64 {
	switch m {
	case MatGrass:
		return 1.5
	case MatRoof:
		return 1.35
	case MatFoliage:
		return 0.7
	case MatDoor, MatTrunk:
		return 1.2
	default:
		return 1.0
	}
}

func renderStrokes(fb *Framebuffer, fld *Field, cam Camera, rimSS int, worldPerPixel float64) {
	w, h := fb.W, fb.H
	layers := defaultLayers()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			p := fb.Pix[i]
			if !p.Hit || nearEdge(fb, x, y, rimSS) {
				continue
			}
			// Never hatch downward-facing undersides: they are thin structural
			// pieces and would otherwise accumulate noisy clipped marks.
			if p.Normal.Y < -0.25 {
				continue
			}
			dir := fld.Dir[i]
			if dir.Len2() < 1e-10 {
				continue
			}
			ink := inkColor(p.Mat)
			ssScale := 2.0 // framebuffer is 2x the output resolution
			// World-anchored cell coordinates keep patterns stable across views.
			px := p.Point.Dot(cam.Right)
			py := p.Point.Dot(cam.Up)
			perp := Vec3{-dir.Y, dir.X, 0}
			along := Vec3{dir.X, dir.Y, 0}
			for _, l := range layers {
				if p.Tone > l.toneStart {
					continue
				}
				cell := l.cell * materialCellScale(p.Mat) * ssScale * worldPerPixel
				length := l.dashLen * materialDashScale(p.Mat) * ssScale * worldPerPixel
				width := l.width * ssScale * worldPerPixel
				baseU := math.Floor(px/cell) + 1024
				baseV := math.Floor(py/cell) + 1024
				hitMark := false
				bestDist := width
				bestAlong := 0.0
				halfL := length / 2
				for k := 0; k < l.density; k++ {
					su := (hash3(baseU, baseV, l.seed+float64(k)*3.1) - 0.5) * 0.8 * cell
					sv := (hash3(baseV, baseU, l.seed+9.0+float64(k)*2.7) - 0.5) * 0.8 * cell
					seedX := (baseU-1024+0.5)*cell + su
					seedY := (baseV-1024+0.5)*cell + sv
					dx, dy := px-seedX, py-seedY
					dAlong := dx*along.X + dy*along.Y
					dPerp := dx*perp.X + dy*perp.Y
					clamped := clampf(dAlong, -halfL, halfL)
					remX := dAlong - clamped
					dist := math.Sqrt(remX*remX + dPerp*dPerp)
					if dist <= width && dist <= bestDist {
						bestDist = dist
						bestAlong = dAlong
						hitMark = true
					}
				}
				if !hitMark {
					continue
				}
				edge := bestDist / width
				soft := 0.8 + 0.2*(1-edge)
				tEnd := clampf((halfL-math.Abs(bestAlong))/(halfL*0.4+1e-9), 0, 1)
				a := l.alpha * soft * (0.6 + 0.4*tEnd)
				fb.RGB[i*3+0] = blendByte(fb.RGB[i*3+0], ink[0], a)
				fb.RGB[i*3+1] = blendByte(fb.RGB[i*3+1], ink[1], a)
				fb.RGB[i*3+2] = blendByte(fb.RGB[i*3+2], ink[2], a)
			}
		}
	}
	drawOutlines(fb, fld)
}

func drawOutlines(fb *Framebuffer, fld *Field) {
	w, h := fb.W, fb.H
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			p := fb.Pix[i]
			if !p.Hit || !fld.Edge[i] {
				continue
			}
			ink := inkColor(p.Mat)
			silhouette := false
			for _, q := range [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}} {
				nx, ny := q[0], q[1]
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					silhouette = true
					break
				}
				n := fb.Pix[ny*w+nx]
				if !n.Hit || n.Obj != p.Obj {
					silhouette = true
					break
				}
			}
			alpha := 0.45
			if silhouette {
				alpha = 0.85
				ink = [3]byte{ink[0] / 2, ink[1] / 2, ink[2] / 2}
			}
			fb.RGB[i*3+0] = blendByte(fb.RGB[i*3+0], ink[0], alpha)
			fb.RGB[i*3+1] = blendByte(fb.RGB[i*3+1], ink[1], alpha)
			fb.RGB[i*3+2] = blendByte(fb.RGB[i*3+2], ink[2], alpha)
		}
	}
}

func nearEdge(fb *Framebuffer, x, y, radius int) bool {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			nx, ny := x+dx, y+dy
			if nx < 0 || ny < 0 || nx >= fb.W || ny >= fb.H {
				return true
			}
			if !fb.Pix[ny*fb.W+nx].Hit {
				return true
			}
			if fb.Pix[ny*fb.W+nx].Obj != fb.Pix[y*fb.W+x].Obj ||
				fb.Pix[ny*fb.W+nx].Face != fb.Pix[y*fb.W+x].Face {
				return true
			}
		}
	}
	return false
}

func blendByte(dst byte, src byte, a float64) byte {
	v := float64(dst)*(1-a) + float64(src)*a
	return clampByte(v)
}
