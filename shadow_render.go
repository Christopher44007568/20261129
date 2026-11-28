package main

import (
	"image"
	"image/color"
	"math"
)

func renderShadowMap(batches []CasterBatch, res int) (*ShadowRig, PassStats) {
	rig := fitShadowRig(res, res, batches)
	return renderShadowMapWithRig(batches, rig)
}

func renderShadowMapWithRig(batches []CasterBatch, rig *ShadowRig) (*ShadowRig, PassStats) {
	stats := PassStats{DrawCalls: len(batches)}
	for _, batch := range batches {
		for _, tri := range batch.Tris {
			stats.TrianglesIn++
			stats.VertexTransforms += 3
			rasterizeShadowTriangle(rig, tri, &stats)
		}
	}
	stats.Finish()
	return rig, stats
}

func rasterizeShadowTriangle(rig *ShadowRig, tri Triangle, stats *PassStats) {
	ax, ay, az := rig.project(tri.V[0].Pos)
	bx, by, bz := rig.project(tri.V[1].Pos)
	cx, cy, cz := rig.project(tri.V[2].Pos)
	minX := int(math.Floor(math.Min(ax, math.Min(bx, cx))))
	maxX := int(math.Ceil(math.Max(ax, math.Max(bx, cx))))
	minY := int(math.Floor(math.Min(ay, math.Min(by, cy))))
	maxY := int(math.Ceil(math.Max(ay, math.Max(by, cy))))
	if maxX < 0 || minX >= rig.W || maxY < 0 || minY >= rig.H {
		stats.TrianglesCull++
		return
	}
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= rig.W {
		maxX = rig.W - 1
	}
	if maxY >= rig.H {
		maxY = rig.H - 1
	}
	area := edge2(ax, ay, bx, by, cx, cy)
	if math.Abs(area) < 1e-9 {
		stats.TrianglesCull++
		return
	}
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			sx := float64(px) + 0.5
			sy := float64(py) + 0.5
			w0 := edge2(bx, by, cx, cy, sx, sy) / area
			w1 := edge2(cx, cy, ax, ay, sx, sy) / area
			w2 := edge2(ax, ay, bx, by, sx, sy) / area
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			stats.FragmentsIn++
			if tri.Mat == MatFoliage {
				u := w0*tri.V[0].UV.X + w1*tri.V[1].UV.X + w2*tri.V[2].UV.X
				v := w0*tri.V[0].UV.Y + w1*tri.V[1].UV.Y + w2*tri.V[2].UV.Y
				if !DappleMask(tri.Seed, u, v) {
					stats.AlphaDiscard++
					continue
				}
			}
			depth := w0*az + w1*bz + w2*cz
			idx := py*rig.W + px
			if depth < rig.Depth[idx] {
				rig.Depth[idx] = depth
				stats.FragmentsDraw++
			} else {
				stats.DepthFail++
			}
		}
	}
}

func edge2(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func shadowMapImage(rig *ShadowRig) *image.RGBA {
	minD, maxD := math.Inf(1), math.Inf(-1)
	for _, d := range rig.Depth {
		if !math.IsInf(d, 1) {
			minD = math.Min(minD, d)
			maxD = math.Max(maxD, d)
		}
	}
	if math.IsInf(minD, 1) {
		minD, maxD = 0, 1
	}
	span := maxD - minD
	if span < 1e-6 {
		span = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, rig.W, rig.H))
	for y := 0; y < rig.H; y++ {
		for x := 0; x < rig.W; x++ {
			d := rig.Depth[y*rig.W+x]
			c := color.RGBA{236, 232, 216, 255}
			if !math.IsInf(d, 1) {
				t := clamp((d-minD)/span, 0, 1)
				v := uint8(40 + 95*t)
				c = color.RGBA{v, uint8(float64(v) * 1.08), uint8(float64(v) * 0.88), 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	drawShadowMapGrid(img, rig.W, rig.H)
	return img
}

func drawShadowMapGrid(img *image.RGBA, w, h int) {
	for x := 0; x < w; x += w / 8 {
		for y := 0; y < h; y++ {
			c := img.RGBAAt(x, y)
			c.R = uint8(0.88*float64(c.R) + 0.12*235)
			c.G = uint8(0.88*float64(c.G) + 0.12*228)
			c.B = uint8(0.88*float64(c.B) + 0.12*210)
			img.SetRGBA(x, y, c)
		}
	}
	for y := 0; y < h; y += h / 8 {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(x, y)
			c.R = uint8(0.88*float64(c.R) + 0.12*235)
			c.G = uint8(0.88*float64(c.G) + 0.12*228)
			c.B = uint8(0.88*float64(c.B) + 0.12*210)
			img.SetRGBA(x, y, c)
		}
	}
}
