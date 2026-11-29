package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

func relAt(e *FilterErrorData, fx, fy float64) float64 {
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	x1 := minInt(x0+1, e.Width-1)
	y1 := minInt(y0+1, e.Height-1)
	x0 = maxInt(0, minInt(x0, e.Width-1))
	y0 = maxInt(0, minInt(y0, e.Height-1))
	a := e.Rel[y0*e.Width+x0]*(1-tx) + e.Rel[y0*e.Width+x1]*tx
	b := e.Rel[y1*e.Width+x0]*(1-tx) + e.Rel[y1*e.Width+x1]*tx
	return a*(1-ty) + b*ty
}

func renderErrorMap(e *FilterErrorData) *image.RGBA {
	const (
		cw     = 768
		ch     = 416
		mapX   = 24
		mapY   = 76
		mapW   = 480
		mapH   = 240
		sideX  = 524
		sideW  = 220
		imageH = 110
	)
	out := image.NewRGBA(image.Rect(0, 0, cw, ch))
	bg := color.RGBA{R: 7, G: 10, B: 15, A: 255}
	panel := color.RGBA{R: 13, G: 18, B: 27, A: 255}
	fillRect(out, 0, 0, cw, ch, bg)
	fillRect(out, 16, 70, 512, 316, panel)
	fillRect(out, 516, 70, 756, 370, panel)
	fillRect(out, 16, 12, cw-16, 14, color.RGBA{R: 34, G: 210, B: 220, A: 255})

	white := color.RGBA{R: 225, G: 235, B: 242, A: 255}
	muted := color.RGBA{R: 130, G: 150, B: 166, A: 255}
	cyan := color.RGBA{R: 108, G: 224, B: 235, A: 255}
	warm := color.RGBA{R: 255, G: 183, B: 94, A: 255}

	drawText(out, 24, 22, 2, white, "SPECULAR PREFILTER ERROR")
	drawText(out, 24, 48, 1, muted,
		fmt.Sprintf("LEVEL %d   ROUGHNESS %.3f   ALPHA %.4f   DETERMINISTIC QUADRATURE",
			e.Level, e.Roughness, e.Alpha))
	drawText(out, 24, 60, 1, cyan, "RELATIVE LUMINANCE ERROR - FALSE COLOR")

	for y := 0; y < mapH; y++ {
		fy := (float64(y) + 0.5) / float64(mapH) * float64(e.Height)
		for x := 0; x < mapW; x++ {
			fx := (float64(x) + 0.5) / float64(mapW) * float64(e.Width)
			t := relAt(e, fx, fy) / e.DisplayScale
			out.SetRGBA(mapX+x, mapY+y, heatColor(t))
		}
	}
	drawBorder(out, mapX, mapY, mapW, mapH, color.RGBA{R: 83, G: 103, B: 123, A: 255})

	for x := 0; x < mapW; x++ {
		t := float64(x) / float64(mapW-1)
		c := heatColor(t)
		fillRect(out, mapX+x, 326, mapX+x+1, 338, c)
	}
	drawBorder(out, mapX, 326, mapW, 12, color.RGBA{R: 83, G: 103, B: 123, A: 255})
	drawText(out, mapX, 342, 1, muted, "0")
	drawText(out, mapX+mapW/2-12, 342, 1, muted, fmt.Sprintf("%.1f%%", 50*e.DisplayScale))
	drawText(out, mapX+mapW-42, 342, 1, muted, fmt.Sprintf("%.1f%%", 100*e.DisplayScale))
	drawText(out, mapX, 360, 1, muted, "BLUE: LOW ERROR      ORANGE/RED: HIGH ERROR")

	drawText(out, sideX, 76, 1, cyan, "REFERENCE")
	drawBilinear(out, e.Reference, sideX, 88, sideW, imageH, 0.92)
	drawBorder(out, sideX, 88, sideW, imageH, color.RGBA{R: 65, G: 83, B: 102, A: 255})

	drawText(out, sideX, 206, 1, warm, "PRODUCTION / 2X SOURCE")
	drawBilinear(out, e.Production, sideX, 218, sideW, imageH, 0.92)
	drawBorder(out, sideX, 218, sideW, imageH, color.RGBA{R: 65, G: 83, B: 102, A: 255})

	drawText(out, sideX, 338, 1, muted, fmt.Sprintf("REL L2   %.5f", e.RelativeL2))
	drawText(out, sideX, 350, 1, white, fmt.Sprintf("MEAN %.3f%%   P99 %.3f%%", 100*e.MeanRelative, 100*e.P99Relative))
	drawText(out, sideX, 362, 1, white, fmt.Sprintf("MAX  %.3f%%", 100*e.MaxRelative))

	drawText(out, 24, 388, 1, muted, "GGX SURFACE NORMAL SAMPLING / SOLID ANGLE WEIGHTED / ENERGY NORMALIZED")
	drawText(out, 24, 400, 1, muted, "P99 CLIPS THE COLOR SCALE; THE ERROR FIELD REMAINS LINEAR")
	return out
}
