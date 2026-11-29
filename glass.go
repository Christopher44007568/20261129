package main

import "math"

const (
	leadHalfWidth   = 0.0105
	leadBorderWidth = 0.009
)

type WindowLayer struct {
	Open     []float64
	Outer    []float64
	Lead     []float64
	Pane     []V3
	Transmit []V3
	Piece    []int
}

func newWindowLayer() *WindowLayer {
	n := imageWidth * imageHeight
	return &WindowLayer{
		Open:     make([]float64, n),
		Outer:    make([]float64, n),
		Lead:     make([]float64, n),
		Pane:     make([]V3, n),
		Transmit: make([]V3, n),
		Piece:    make([]int, n),
	}
}

func buildWindowLayer(view WindowView, cells []Cell) *WindowLayer {
	layer := newWindowLayer()
	index := newCellGrid(cells)
	for i := range layer.Piece {
		layer.Piece[i] = -1
	}

	minX := int(view.CX - view.Outer.Half*view.SX - 4)
	maxX := int(view.CX + view.Outer.Half*view.SX + 4)
	for y := 0; y < imageHeight; y++ {
		for x := minX; x <= maxX; x++ {
			if x < 0 || x >= imageWidth {
				continue
			}
			outer := pixelArchCoverage(view, x, y, true)
			if outer == 0 {
				continue
			}
			i := y*imageWidth + x
			layer.Outer[i] = outer
			open := pixelArchCoverage(view, x, y, false)
			layer.Open[i] = open
			if open == 0 {
				continue
			}

			var paneSum, transmitSum V3
			inside, leadHits := 0, 0
			centerPiece := -1
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					u, v := view.UV(
						float64(x)+0.25+float64(sx)*0.5,
						float64(y)+0.25+float64(sy)*0.5,
					)
					if !view.Inner.Contains(u, v) {
						continue
					}
					inside++
					first, second, d1, d2 := index.twoNearest(u, v)
					if first < 0 {
						continue
					}
					if sx == 0 && sy == 0 {
						centerPiece = first
					}
					edge := math.Inf(1)
					if second >= 0 {
						edge = (d2 - d1) * 0.5
					}
					if edge <= leadHalfWidth ||
						view.Inner.Clearance(u, v) <= leadBorderWidth {
						leadHits++
						continue
					}
					cell := cells[first]
					color := paneTexture(cell, u, v, edge)
					paneSum = paneSum.Add(color)
					transmitSum = transmitSum.Add(color.Mul(cell.Transmit))
				}
			}
			if inside > 0 {
				layer.Lead[i] = float64(leadHits) / float64(inside)
			}
			if inside > leadHits {
				denom := float64(inside - leadHits)
				layer.Pane[i] = paneSum.Mul(1 / denom)
				layer.Transmit[i] = transmitSum.Mul(1 / denom)
			}
			layer.Piece[i] = centerPiece
		}
	}
	return layer
}

func paneTexture(cell Cell, u, v, edge float64) V3 {
	seed := cell.Seed
	ox := (hash01(int(seed), 1, 0x51ed) - 0.5) * 10
	oy := (hash01(int(seed>>13), 2, 0x51ed) - 0.5) * 10

	cloud := fbm(u*9.5+ox, v*8.0+oy, 4, seed^0x9e37)
	fine := fbm(u*24.0-oy, v*31.0+ox, 3, seed^0x7f4a)
	streak := ridgedNoise(u*3.2+ox, v*27.0+oy, 3, seed^0x4be1)
	facet := fbm(u*4.3+oy, v*12.0+ox, 2, seed^0xa53c)

	shade := 0.78 + 0.30*cloud + 0.13*(fine-0.5)
	shade += 0.08 * (streak - 0.5)
	shade *= 0.84 + 0.16*smoothstep(leadHalfWidth, 0.035, edge)
	shade *= 0.94 + 0.08*facet

	dx := u - cell.Center.X
	dy := v - cell.Center.Y
	core := math.Exp(-(dx*dx + dy*dy) * 23)
	color := cell.Color.Mul(shade)
	color = color.Add(cell.Color.Mul(core * 0.10))
	rim := smoothstep(leadHalfWidth, leadHalfWidth+0.006, edge) *
		(1 - smoothstep(leadHalfWidth+0.006, leadHalfWidth+0.022, edge))
	color = color.Add(cell.Color.Mul(rim * (0.055 + 0.045*streak)))
	return vec(clamp01(color.X), clamp01(color.Y), clamp01(color.Z))
}

func leadColorAt(x, y int, night bool) V3 {
	n := valueNoise(float64(x)*0.11, float64(y)*0.11, 0xc0de)
	base := vec(0.010, 0.009, 0.008)
	if night {
		base = vec(0.006, 0.0055, 0.005)
	}
	return base.Mul(0.72 + 0.55*n)
}

func glassColor(layer *WindowLayer, i, x, y int, night bool) V3 {
	pane := layer.Pane[i]
	transmit := layer.Transmit[i]
	var c V3
	if night {
		c = transmit.Mul(1.75).Add(pane.Mul(0.12))
		c = aces(c, 1.10)
	} else {
		c = transmit.Mul(0.94).Add(pane.Mul(0.16))
		sky := vec(0.018, 0.023, 0.030)
		c = c.Add(sky)
		c = aces(c, 1.05)
	}
	lead := clamp01(layer.Lead[i])
	if lead > 0 {
		c = c.Lerp(leadColorAt(x, y, night), lead*0.985)
	}
	return c
}
