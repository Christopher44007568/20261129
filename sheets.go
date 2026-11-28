package main

import (
	"fmt"
	"image"
	"image/color"
)

var lightStudy = []Light{
	{Azimuth: -2.36, Elevation: 0.91},
	{Azimuth: -0.48, Elevation: 0.84},
	{Azimuth: 0.92, Elevation: 0.98},
	{Azimuth: 2.30, Elevation: 0.88},
}

func RenderCausticsSheet(field HeightField, size int) *image.RGBA {
	half := size / 2
	canvas := image.NewRGBA(image.Rect(0, 0, half*2, half*2))
	cfg := DefaultCausticConfig(half)
	labelColor := color.RGBA{166, 231, 218, 255}
	shadowColor := color.RGBA{1, 17, 20, 255}

	for i, light := range lightStudy {
		cm := AccumulateCaustics(field, light, cfg)
		panel := RenderPoolPanel(light, cm, half, true)
		label := fmt.Sprintf("L%d", i+1)
		drawText(panel, 16, 17, label, 2, shadowColor)
		drawText(panel, 15, 16, label, 2, labelColor)
		drawLightMarker(panel, half-25, 23, light, labelColor)
		copyPanel(canvas, panel, (i%2)*half, (i/2)*half)
	}
	drawDividers(canvas, half, color.RGBA{1, 16, 19, 255})
	return canvas
}

func RenderCausticsOffSheet(field HeightField, size int) *image.RGBA {
	half := size / 2
	canvas := image.NewRGBA(image.Rect(0, 0, half*2, half*2))
	panel := RenderPoolPanel(Light{}, CausticMap{}, half, false)
	labelColor := color.RGBA{92, 126, 127, 255}
	shadowColor := color.RGBA{2, 15, 17, 255}

	for i, light := range lightStudy {
		drawText(panel, 16, 17, fmt.Sprintf("OFF %d", i+1), 2, shadowColor)
		drawText(panel, 15, 16, fmt.Sprintf("OFF %d", i+1), 2, labelColor)
		drawLightMarker(panel, half-25, 23, light, color.RGBA{52, 81, 81, 255})
		copyPanel(canvas, panel, (i%2)*half, (i/2)*half)
		// Remove the previous marker and label before painting the next panel.
		panel = RenderPoolPanel(Light{}, CausticMap{}, half, false)
	}
	drawDividers(canvas, half, color.RGBA{1, 12, 14, 255})
	return canvas
}

func copyPanel(dst, src *image.RGBA, ox, oy int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			si := src.PixOffset(x, y)
			di := dst.PixOffset(ox+x, oy+y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}

func drawDividers(img *image.RGBA, half int, c color.RGBA) {
	for x := 0; x < half*2; x++ {
		fillRect(img, x, half, 1, 1, c)
	}
	for y := 0; y < half*2; y++ {
		fillRect(img, half, y, 1, 1, c)
	}
}
