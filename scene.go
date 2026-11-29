package main

import (
	"fmt"
	"math"
)

type Scene struct {
	View              WindowView
	Cells             []Cell
	Layer             *WindowLayer
	MinCenterDistance float64
}

func buildScene(seed int64) (*Scene, error) {
	view := defaultWindowView()
	cells := generateCells(view.Inner, seed, 178)
	if len(cells) != 178 {
		return nil, fmt.Errorf("generated %d cells, want 178", len(cells))
	}

	minDistance := math.Inf(1)
	for i := range cells {
		for j := i + 1; j < len(cells); j++ {
			d := math.Hypot(
				cells[i].Center.X-cells[j].Center.X,
				cells[i].Center.Y-cells[j].Center.Y,
			)
			if d < 1e-9 {
				return nil, fmt.Errorf("cells %d and %d share a center", i, j)
			}
			minDistance = math.Min(minDistance, d)
		}
	}
	if minDistance < 0.055 {
		return nil, fmt.Errorf("cell centers too close: %.5f", minDistance)
	}

	layer := buildWindowLayer(view, cells)
	return &Scene{
		View: view, Cells: cells, Layer: layer,
		MinCenterDistance: minDistance,
	}, nil
}

func (s *Scene) stats() manifest {
	leadPixels, openPixels := 0, 0
	for i, open := range s.Layer.Open {
		if open > 0.01 {
			openPixels++
			if s.Layer.Lead[i] > 0.5 {
				leadPixels++
			}
		}
	}
	coverage := 0.0
	if openPixels > 0 {
		coverage = float64(leadPixels) / float64(openPixels)
	}
	return manifest{
		Width: imageWidth, Height: imageHeight,
		Cells: len(s.Cells), MinCenterDistance: s.MinCenterDistance,
		LeadCoverage: coverage, ProjectionGain: projectionGain,
		MaxProjectionRatio: projectionEnergyCap().Max(),
	}
}

func renderFront(scene *Scene) *frame {
	out := newFrame()
	view := scene.View
	for y := 0; y < imageHeight; y++ {
		fy := float64(y) + 0.5
		for x := 0; x < imageWidth; x++ {
			fx := float64(x) + 0.5
			i := y*imageWidth + x
			c := stoneWall(fx, fy, false)

			outer := scene.Layer.Outer[i]
			open := scene.Layer.Open[i]
			if outer == 0 {
				u, v := view.UV(fx, fy)
				d := -view.Outer.Clearance(u, v)
				if d >= 0 && d < 0.045 {
					c = c.Mul(1 - 0.28*math.Exp(-d*72))
				}
			}
			if outer > 0 {
				ring := outer * (1 - open)
				frameColor := frameStone(fx, fy, view, false)
				c = c.Lerp(frameColor, ring)
				if open > 0 {
					c = c.Lerp(glassColor(scene.Layer, i, x, y, false), open)
				}
			}
			c = finishPixel(c, x, y, 1.0)
			out.set(x, y, c)
		}
	}
	return out
}

func renderNight(scene *Scene) *frame {
	out := newFrame()
	view := scene.View
	for y := 0; y < imageHeight; y++ {
		fy := float64(y) + 0.5
		for x := 0; x < imageWidth; x++ {
			fx := float64(x) + 0.5
			i := y*imageWidth + x
			c := stoneWall(fx, fy, true)

			u, v := view.UV(fx, fy)
			if !view.Outer.Contains(u, v) {
				d := -view.Outer.Clearance(u, v)
				if d < 0.22 {
					glow := math.Exp(-math.Max(0, d)*13.5) * 0.16
					c = c.Add(vec(0.55, 0.34, 0.15).Mul(glow))
				}
			}

			outer := scene.Layer.Outer[i]
			open := scene.Layer.Open[i]
			if outer > 0 {
				ring := outer * (1 - open)
				c = c.Lerp(frameStone(fx, fy, view, true), ring)
				if open > 0 {
					glass := glassColor(scene.Layer, i, x, y, true)
					c = c.Lerp(glass, open)
					edgeGlow := open * math.Pow(1-open, 0.65) * 0.16
					c = c.Add(vec(0.16, 0.10, 0.04).Mul(edgeGlow))
				}
			}
			c = finishPixel(c, x, y, 0.95)
			out.set(x, y, c)
		}
	}
	return out
}

func finishPixel(c V3, x, y int, exposure float64) V3 {
	fx := (float64(x) + 0.5) / imageWidth
	fy := (float64(y) + 0.5) / imageHeight
	dx, dy := fx-0.5, fy-0.48
	vignette := 1 - 0.23*smoothstep(0.18, 0.78, math.Hypot(dx*0.92, dy))
	c = c.Mul(vignette * exposure)

	n := hash01(x, y, 0xa17e) - 0.5
	c = c.Add(vec(n, n, n).Mul(0.0022))
	return c.Clamp01()
}
