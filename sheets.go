package main

import (
	"fmt"
	"image"
)

// renderRingSheet renders the six-stop circular walkthrough.
func renderRingSheet(rn *Renderer) *image.RGBA {
	const gap, margin, header, labelH, footer = 16, 24, 76, 26, 40
	cols := 3
	rows := (len(pathStops) + cols - 1) / cols
	w := margin*2 + cols*viewW + (cols-1)*gap
	h := header + rows*(viewH+labelH) + (rows-1)*gap + footer + margin
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(sheet, 0, 0, w, h, sheetBG)
	drawText(sheet, margin, 18, 3, "INDOOR RING PATH / SIX-VIEW WALKTHROUGH", 225, 232, 240)
	drawText(sheet, margin, 48, 2, "TWO LOCAL PROBES / PER-EYE WEIGHTS / NORMAL-CORRECTED BOUNDARY BLEND", 140, 150, 160)
	for i, stop := range pathStops {
		cam := ringCam(stop, -eyeHalf, float64(viewW)/float64(viewH))
		buf := renderEye(rn, cam, viewW, viewH, nil)
		tile := toImage(buf, viewW, viewH)
		x := margin + (i%cols)*(viewW+gap)
		y := header + (i/cols)*(viewH+labelH+gap)
		fillRect(sheet, x-2, y-2, x+viewW+2, y+viewH+2, sheetPanel)
		blit(sheet, tile, x, y)
		label := fmt.Sprintf("STOP %d/%d DEG/LEFT EYE", i+1, int(stop))
		drawText(sheet, x, y+viewH+6, 2, label, 225, 232, 240)
		fmt.Println("rendered stop", i+1)
	}
	drawText(sheet, margin, h-footer+8, 2,
		"REFLECTIONS USE BOTH PROBES ONLY AFTER NORMAL CORRECTION AND VISIBILITY TESTS",
		140, 150, 160)
	return sheet
}

// renderFeatureSheet renders both eyes plus four diagnostic maps at the
// given path stop, and accumulates render statistics.
func renderFeatureSheet(rn *Renderer, stop float64) (*image.RGBA, statsOut) {
	const gap, margin, header, labelH, footer = 16, 24, 76, 26, 40
	cols := 3
	w := margin*2 + cols*viewW + (cols-1)*gap
	h := header + 2*(viewH+labelH) + gap + footer + margin
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(sheet, 0, 0, w, h, sheetBG)
	drawText(sheet, margin, 18, 3, "REFLECTION FEATURES / LOCAL PROBE BOUNDARY", 225, 232, 240)
	drawText(sheet, margin, 48, 2, "TWO LOCAL PROBES / PER-EYE WEIGHTS / NORMAL-CORRECTED BOUNDARY BLEND", 140, 150, 160)

	aspect := float64(viewW) / float64(viewH)
	featsL := make([]Feat, viewW*viewH)
	featsR := make([]Feat, viewW*viewH)
	bufL := renderEye(rn, ringCam(stop, -eyeHalf, aspect), viewW, viewH, featsL)
	bufR := renderEye(rn, ringCam(stop, +eyeHalf, aspect), viewW, viewH, featsR)
	fmt.Println("rendered feature eyes")

	tiles := []struct {
		img   *image.RGBA
		label string
	}{
		{toImage(bufL, viewW, viewH), "LEFT EYE / FINAL"},
		{toImage(bufR, viewW, viewH), "RIGHT EYE / FINAL"},
		{featImage(featsL, viewW, viewH, mapWeights), "WEIGHTS R=A G=B B=ENV"},
		{featImage(featsL, viewW, viewH, mapCorrection), "NORMAL CORRECT/HIT LOCK"},
		{featImage(featsL, viewW, viewH, mapBoundary), "BOUNDARY BLEND + FALLBACK"},
		{deltaImage(featsL, featsR, viewW, viewH), "PER-EYE WEIGHT DELTA"},
	}
	for i, t := range tiles {
		x := margin + (i%cols)*(viewW+gap)
		y := header + (i/cols)*(viewH+labelH+gap)
		fillRect(sheet, x-2, y-2, x+viewW+2, y+viewH+2, sheetPanel)
		blit(sheet, t.img, x, y)
		drawText(sheet, x, y+viewH+6, 2, t.label, 225, 232, 240)
	}
	drawText(sheet, margin, h-footer+8, 2,
		"RED PROBE A / GREEN PROBE B / BLUE ENV FALLBACK / MAGENTA REJECTED RAY",
		140, 150, 160)

	var st statsOut
	st.LeftEye = eyeStatsFrom(featsL)
	st.RightEye = eyeStatsFrom(featsR)
	return sheet, st
}
