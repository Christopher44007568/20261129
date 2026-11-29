package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"hatchlab"
)

func renderMotionStrip(samples int) *image.RGBA {
	const (
		panelW = 450
		panelH = 360
		margin = 24
		gap    = 16
		header = 62
		footer = 42
	)
	width := margin*2 + panelW*4 + gap*3
	height := header + panelH + footer
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	bg := color.RGBA{233, 226, 210, 255}
	ink := color.RGBA{43, 39, 34, 255}
	muted := color.RGBA{102, 94, 82, 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dst.SetRGBA(x, y, bg)
		}
	}
	drawText(dst, margin, 18, "VIEW PAN / CONTINUOUS WORLD-ANCHORED LINES", 3, ink)

	base := hatchlab.Camera{
		Eye:    hatchlab.V(0.24, 1.72, 1.95),
		Target: hatchlab.V(-0.04, 0, 0.02),
		Up:     hatchlab.V(0, 1, 0),
		FovY:   42 * math.Pi / 180,
	}
	for i := 0; i < 4; i++ {
		shift := 0.018 * float64(i)
		cam := base
		cam.Eye.X += shift
		cam.Target.X += shift
		scene := &hatchlab.Cloth{Cam: cam}
		img := hatchlab.Render(scene, hatchlab.RenderOptions{
			Width: panelW, Height: panelH, Samples: samples,
		})
		x := margin + i*(panelW+gap)
		drawBilinear(dst, x, header, img, panelW, panelH)
		strokeRect(dst, x-1, header-1, x+panelW, header+panelH, ink)
		drawText(dst, x, header+panelH+12, fmt.Sprintf("PAN +%.3f", shift), 2, muted)
	}
	return dst
}
