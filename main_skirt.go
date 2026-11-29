package main

import (
	"halftone/font"
	"halftone/halftone"
	"image"
	"math"
)

const skirtLength = 48.0

func skirtSurface(angleDegrees, centerX, centerYMM float64) halftone.Surface {
	angle := angleDegrees * math.Pi / 180
	// Rotate the garment around its own centre (0, skirtLength/2).
	tx := centerX + math.Sin(angle)*skirtLength/2
	ty := centerYMM - math.Cos(angle)*skirtLength/2
	return halftone.Surface{
		Field:   halftone.SkirtField(skirtLength, 6),
		Screen:  halftone.NewScreen(screenLPI, 15),
		Ink:     ink,
		DotGain: 0.12,
		// Local y runs 0 (waist) to skirtLength (hem); place the garment
		// centre at the requested world point, then rotate around it.
		Transform: halftone.Rotation(angle, tx, ty),
	}
}

func renderSkirt(path string) error {
	panelMM := 56.0
	panelPx := mm(panelMM)
	gap := mm(3)
	bodyW := panelPx*2 + gap*3
	bodyH := panelPx + 26 + gap*2
	body := image.NewNRGBA(image.Rect(0, 0, bodyW, bodyH))
	fill(body, paperNRGBA())

	center := panelMM / 2
	upright := newRenderer(pixelsPerMM).Render(panelPx, panelPx,
		[]halftone.Surface{skirtSurface(0, center, center)})
	rotated := newRenderer(pixelsPerMM).Render(panelPx, panelPx,
		[]halftone.Surface{skirtSurface(35, center, center)})

	paste(body, upright, gap, gap+26)
	paste(body, rotated, gap*2+panelPx, gap+26)
	font.DrawString(body, gap, gap+6, 2, "0 DEG", text)
	font.DrawString(body, gap*2+panelPx, gap+6, 2, "35 DEG ROTATION", text)

	return savePNG(path, titledCanvas(body, "SKIRT PLEATS - DOTS ROTATE WITH THE FABRIC"))
}
