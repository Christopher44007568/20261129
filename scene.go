package main

import (
	"math"
	"sort"
)

type Frame struct {
	Index int
	Phase float64
}

func frameAt(index int) Frame {
	index = ((index % FrameCount) + FrameCount) % FrameCount
	return Frame{Index: index, Phase: float64(index) / FrameCount}
}

// RenderFrame returns a fully composited HUD frame in the requested mode.
func RenderFrame(index int, mode Mode) *Canvas {
	frame := frameAt(index)
	canvas := NewCanvas(HUDWidth, HUDHeight)
	drawBackground(canvas)
	layers := RenderLayers(frame)
	order := []LayerID{LayerAuxiliary, LayerObjective, LayerWarning, LayerCrosshair}
	for _, id := range order {
		canvas.Composite(layers[id], 0, 0)
	}
	return transformMode(canvas, mode)
}

// RenderLayers renders each operational layer on a transparent canvas. The
// map is keyed by layer identity for isolated review and regression tests.
func RenderLayers(frame Frame) map[LayerID]*Canvas {
	layers := make(map[LayerID]*Canvas, len(layerSpecs))
	for _, id := range []LayerID{LayerWarning, LayerObjective, LayerAuxiliary, LayerCrosshair} {
		canvas := NewCanvas(HUDWidth, HUDHeight)
		switch id {
		case LayerWarning:
			drawWarning(canvas, frame)
		case LayerObjective:
			drawObjective(canvas, frame)
		case LayerAuxiliary:
			drawAuxiliary(canvas, frame)
		case LayerCrosshair:
			drawCrosshair(canvas, frame)
		}
		layers[id] = canvas
	}
	return layers
}

func RenderLayer(index int, id LayerID, mode Mode) *Canvas {
	return transformMode(RenderLayers(frameAt(index))[id], mode)
}

func drawBackground(c *Canvas) {
	c.FillRect(0, 0, HUDWidth, HUDHeight, colBackground)

	const tile = 60
	for row := 0; row < HUDHeight/tile+1; row++ {
		for col := 0; col < HUDWidth/tile+1; col++ {
			if (row+col)%2 != 0 {
				continue
			}
			x := float64(col * tile)
			y := float64(row * tile)
			c.FillRect(x, y, tile, tile, colGrid.WithAlpha(0.34))
		}
	}

	for x := 0; x <= HUDWidth; x += tile {
		alpha := 0.12
		width := 1.0
		if x%240 == 0 {
			alpha, width = 0.28, 1.4
		}
		c.Line(float64(x), 0, float64(x), HUDHeight, width, colGridLine.WithAlpha(alpha))
	}
	for y := 0; y <= HUDHeight; y += tile {
		alpha := 0.12
		width := 1.0
		if y%240 == 0 {
			alpha, width = 0.28, 1.4
		}
		c.Line(0, float64(y), HUDWidth, float64(y), width, colGridLine.WithAlpha(alpha))
	}

	// A sparse perspective fan gives the scene depth without competing with
	// the foreground cards.
	vx, vy := 480.0, 360.0
	for i := -7; i <= 8; i++ {
		x := 480.0 + float64(i)*88
		c.Line(vx, vy, x, HUDHeight+20, 1, colGridLine.WithAlpha(0.16))
	}
	c.Line(0, vy, HUDWidth, vy, 1, colGridLine.WithAlpha(0.18))

	for y := 0; y < HUDHeight; y += 4 {
		c.FillRect(0, float64(y), HUDWidth, 1, RGB(0x000000).WithAlpha(0.018))
	}

	// Corner darkening keeps the eye near the center and the warning card.
	for i := 0; i < 48; i++ {
		a := 0.006 + float64(48-i)*0.0011
		c.FillRect(float64(i), 0, 1, HUDHeight, RGB(0x000000).WithAlpha(a))
		c.FillRect(float64(HUDWidth-1-i), 0, 1, HUDHeight, RGB(0x000000).WithAlpha(a))
	}
}

func warningJitter(frame Frame) (int, int) {
	xs := [...]int{0, -2, 1, 2, -1, 1, -2, 0}
	ys := [...]int{0, 1, 0, -1, 0, 1, 0, -1}
	return xs[frame.Index%len(xs)], ys[frame.Index%len(ys)]
}

func pulseAt(frame Frame, cycles float64) float64 {
	return 0.5 + 0.5*math.Sin(2*math.Pi*(frame.Phase*cycles-0.25))
}

func sortedLayerSpecs() []LayerSpec {
	out := append([]LayerSpec(nil), layerSpecs...)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Priority > out[j].Priority
	})
	return out
}
