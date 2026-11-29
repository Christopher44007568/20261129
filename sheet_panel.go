package main

import "fmt"

// drawWeightsPanel renders the sampling-weight bar chart and the
// far-to-near occlusion order legend (panel 04).
func drawWeightsPanel(im *FImage, px, py int, m metrics) {
	drawText(im, px, 578, 2, colYellow[0], colYellow[1], colYellow[2], 1, "04|ORDER + PARALLAX")
	drawTextRight(im, px+540, 578, 2, colDim[0], colDim[1], colDim[2], 1, "PER-CAMERA SORT")
	panel(im, px, py, px+540, 960)
	drawText(im, px+20, py+22, 2, colText[0], colText[1], colText[2], 1, "SAMPLING / NEAR-LAYER WEIGHT")
	drawText(im, px+20, py+42, 1, colDim[0], colDim[1], colDim[2], 1, "NORMALIZED COMBINED WEIGHT AT TARGET T=0")
	drawTextRight(im, px+520, py+22, 1, colDim[0], colDim[1], colDim[2], 1, "W = VIEW X PARALLAX")
	drawTextRight(im, px+520, py+34, 1, colOrange[0], colOrange[1], colOrange[2], 1, "SPARSE GAP: 0.58")
	// bar chart of normalized weights (near layer = most demanding)
	w := NormalizedWeights(len(layers)-1, sourceCameras, targetCamera)
	baseY := py + 190
	maxH := 110.0
	mapX := func(t float64) int {
		return px + 40 + int((t+1.15)/2.3*460)
	}
	// axis
	for x := px + 30; x <= px+510; x++ {
		im.BlendStraight(x, baseY, 0.5, 0.58, 0.64, 0.5)
	}
	// dashed target line
	tx := mapX(targetCamera)
	for y := py + 60; y <= baseY; y += 6 {
		im.BlendStraight(tx, y, colYellow[0], colYellow[1], colYellow[2], 0.7)
		im.BlendStraight(tx, y+1, colYellow[0], colYellow[1], colYellow[2], 0.7)
	}
	drawText(im, tx-3, baseY+26, 2, colYellow[0], colYellow[1], colYellow[2], 1, "T")
	for i, t := range sourceCameras {
		x := mapX(t)
		h := int(w[i] * maxH * 2.2)
		for dy := 0; dy < h; dy++ {
			f := float64(dy) / maxH
			for dx := -5; dx <= 5; dx++ {
				im.BlendStraight(x+dx, baseY-dy, 0.95-0.3*f, 0.45+0.3*f, 0.30, 0.95)
			}
		}
		// marker dot on axis
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				im.BlendStraight(x+dx, baseY+dy, 1, 0.7, 0.4, 1)
			}
		}
		pct := fmt.Sprintf("%.0f%%", w[i]*100)
		drawText(im, x-textW(pct, 2)/2, baseY-h-20, 2, colOrange[0], colOrange[1], colOrange[2], 1, pct)
		lbl := fmt.Sprintf("%+.2f", t)
		drawText(im, x-textW(lbl, 2)/2, baseY+8, 2, colDim[0], colDim[1], colDim[2], 1, lbl)
	}
	// far -> near occlusion order legend
	ly := py + 245
	drawText(im, px+20, ly, 2, colText[0], colText[1], colText[2], 1, "FAR -> NEAR ORDER")
	drawTextRight(im, px+520, ly, 1, colTeal[0], colTeal[1], colTeal[2], 1, "REBUILT PER CAMERA + PIXEL")
	rows := []struct {
		c    [3]float64
		name string
		info string
	}{
		{[3]float64{0.35, 0.65, 0.70}, "BACK WALL", "D 0.96 / P 0.018"},
		{[3]float64{0.95, 0.55, 0.35}, "GLASS A / B", "D CROSS 0.33..0.67 / ORDER FLIPS"},
		{[3]float64{0.90, 0.30, 0.30}, "GLOSSY NEAR", "D 0.05 / P 0.132 / OCCLUDES FAR"},
	}
	for i, r := range rows {
		y := ly + 24 + i*24
		for dy := 0; dy < 10; dy++ {
			for dx := 0; dx < 10; dx++ {
				im.BlendStraight(px+20+dx, y+dy, r.c[0], r.c[1], r.c[2], 1)
			}
		}
		drawText(im, px+40, y+1, 2, colText[0], colText[1], colText[2], 1, r.name)
		drawTextRight(im, px+520, y+1, 1, colDim[0], colDim[1], colDim[2], 1, r.info)
	}
}

// drawStatsBar renders the bottom metrics strip.
func drawStatsBar(im *FImage, m metrics) {
	y0 := 990
	for x := 65; x <= 1735; x++ {
		im.BlendStraight(x, y0, 0.45, 0.55, 0.62, 0.35)
		im.BlendStraight(x, y0+62, 0.45, 0.55, 0.62, 0.35)
	}
	stats := []struct {
		label string
		value string
		c     [3]float64
	}{
		{"PSNR", fmt.Sprintf("%.2f DB", m.PSNR), colTeal},
		{"MEAN ERROR", fmt.Sprintf("%.4f", m.MAE), colOrange},
		{"MEAN CONF", fmt.Sprintf("%.3f", m.MeanConfidence), colYellow},
		{"LOW CONF", fmt.Sprintf("%.2f%%", m.LowConfFraction*100), colPink},
		{"SPEC COLOR DRIFT", fmt.Sprintf("%.5f", m.SpecChromaDrift), colTeal},
	}
	for i, s := range stats {
		x := 95 + i*335
		drawText(im, x, y0+10, 1, colDim[0], colDim[1], colDim[2], 1, s.label)
		drawText(im, x, y0+26, 3, s.c[0], s.c[1], s.c[2], 1, s.value)
	}
}
