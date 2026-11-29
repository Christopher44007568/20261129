package main

import "fmt"

const (
	SheetW = 1800
	SheetH = 1100
)

var (
	colText   = [3]float64{0.82, 0.86, 0.90}
	colDim    = [3]float64{0.45, 0.52, 0.58}
	colTeal   = [3]float64{0.30, 0.85, 0.78}
	colOrange = [3]float64{0.98, 0.55, 0.25}
	colPink   = [3]float64{0.95, 0.40, 0.55}
	colYellow = [3]float64{0.95, 0.80, 0.35}
)

func panel(im *FImage, x0, y0, x1, y1 int) {
	for x := x0; x <= x1; x++ {
		im.BlendStraight(x, y0, 0.45, 0.55, 0.62, 0.35)
		im.BlendStraight(x, y1, 0.45, 0.55, 0.62, 0.35)
	}
	for y := y0; y <= y1; y++ {
		im.BlendStraight(x0, y, 0.45, 0.55, 0.62, 0.35)
		im.BlendStraight(x1, y, 0.45, 0.55, 0.62, 0.35)
	}
}

func blit(im, src *FImage, x0, y0 int) {
	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			r, g, b, a := src.At(x, y)
			im.Over(x0+x, y0+y, r, g, b, a)
		}
	}
}

// RenderSheet composes the six-panel summary sheet.
func RenderSheet(left, interp, right, errImg, confImg *FImage, m metrics) *FImage {
	im := NewFImage(SheetW, SheetH)
	// background
	for y := 0; y < SheetH; y++ {
		fy := float64(y) / SheetH
		for x := 0; x < SheetW; x++ {
			im.Over(x, y, 0.045+0.02*fy, 0.055+0.02*fy, 0.085+0.02*fy, 1)
		}
	}

	// title block
	drawText(im, 66, 48, 2, colTeal[0], colTeal[1], colTeal[2], 1, "LIGHT FIELD / 2.5D RECONSTRUCTION")
	drawText(im, 66, 78, 6, colText[0], colText[1], colText[2], 1, "PARALLAX REORDER")
	drawText(im, 66, 138, 2, colDim[0], colDim[1], colDim[2], 1,
		"MULTI-VIEW SAMPLING / PARALLAX WEIGHTS / OCCLUSION COMPOSITING")
	drawTextRight(im, 1735, 52, 2, colOrange[0], colOrange[1], colOrange[2], 1, "TARGET  T 0.00")
	drawTextRight(im, 1735, 72, 2, colText[0], colText[1], colText[2], 1, "SOURCES  4")
	drawTextRight(im, 1735, 96, 2, colDim[0], colDim[1], colDim[2], 1, "GO STANDARD LIBRARY")
	drawTextRight(im, 1735, 116, 2, colDim[0], colDim[1], colDim[2], 1, "ZERO DEPENDENCIES")
	for x := 66; x <= 405; x++ {
		im.BlendStraight(x, 162, colTeal[0], colTeal[1], colTeal[2], 0.9)
	}
	for x := 406; x <= 1735; x++ {
		im.BlendStraight(x, 162, colOrange[0], colOrange[1], colOrange[2], 0.6)
	}

	// top panels: left / interpolated / right
	heads := []struct {
		label string
		info  string
		img   *FImage
	}{
		{"01|LEFT SAMPLE", "T  -1.00   EXACT", left},
		{"02|INTERPOLATED", "T   0.00   4-VIEW", interp},
		{"03|RIGHT SAMPLE", "T  +1.00   EXACT", right},
	}
	for i, h := range heads {
		px := 65 + i*565
		drawText(im, px, 178, 2, colTeal[0], colTeal[1], colTeal[2], 1, h.label)
		drawTextRight(im, px+540, 178, 2, colDim[0], colDim[1], colDim[2], 1, h.info)
		blit(im, h.img.Downscale(540, 360), px, 200)
		panel(im, px, 200, px+540, 560)
	}

	// bottom-left panel: weights + occlusion order
	drawWeightsPanel(im, 65, 600, m)

	// bottom-middle: error heatmap
	drawText(im, 630, 578, 2, colOrange[0], colOrange[1], colOrange[2], 1, "05|ABSOLUTE ERROR")
	drawTextRight(im, 1170, 578, 2, colText[0], colText[1], colText[2], 1,
		fmt.Sprintf("PSNR %.2f DB", m.PSNR))
	blit(im, errImg.Downscale(540, 360), 630, 600)
	panel(im, 630, 600, 1170, 960)
	drawTextRight(im, 1160, 612, 1, colText[0], colText[1], colText[2], 0.9, "AMPLIFIED HEATMAP")
	drawScaleBar(im, 650, 930, 500, func(v float64) (float64, float64, float64) { return heatRamp(v) })
	drawText(im, 650, 912, 1, colDim[0], colDim[1], colDim[2], 1, "0")
	drawTextRight(im, 1150, 912, 1, colOrange[0], colOrange[1], colOrange[2], 1,
		fmt.Sprintf("ERROR %.3f", m.HeatmapPeak))

	// bottom-right: confidence
	drawText(im, 1195, 578, 2, colTeal[0], colTeal[1], colTeal[2], 1, "06|CONFIDENCE")
	drawTextRight(im, 1735, 578, 2, colText[0], colText[1], colText[2], 1, "HATCH < 0.72")
	blit(im, confImg.Downscale(540, 360), 1195, 600)
	panel(im, 1195, 600, 1735, 960)
	drawTextRight(im, 1725, 612, 1, colText[0], colText[1], colText[2], 0.9, "DIAGONAL HATCH = LOW")
	drawScaleBar(im, 1215, 930, 500, func(v float64) (float64, float64, float64) { return confRamp(v) })
	drawText(im, 1215, 912, 1, colDim[0], colDim[1], colDim[2], 1, "0")
	drawTextRight(im, 1715, 912, 1, colTeal[0], colTeal[1], colTeal[2], 1,
		fmt.Sprintf("MEAN %.3f", m.MeanConfidence))

	drawStatsBar(im, m)

	drawText(im, 66, 1072, 1, colDim[0], colDim[1], colDim[2], 1,
		"SOURCE CAMERAS  -1.00 | -0.58 | +0.58 | +1.00     TARGET  0.00")
	drawTextRight(im, 1735, 1072, 1, colDim[0], colDim[1], colDim[2], 1, "LIGHT FIELD LAB / GO STD LIB")
	return im
}

func drawScaleBar(im *FImage, x, y, w int, ramp func(float64) (float64, float64, float64)) {
	for i := 0; i < w; i++ {
		r, g, b := ramp(float64(i) / float64(w-1))
		for dy := 0; dy < 8; dy++ {
			im.BlendStraight(x+i, y+dy, r, g, b, 1)
		}
	}
}
