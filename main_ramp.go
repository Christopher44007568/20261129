package main

import (
	"halftone/font"
	"halftone/halftone"
	"image"
)

const (
	rampW = 72.0
	rampH = 28.0
)

func rampSurface() halftone.Surface {
	return halftone.Surface{
		Field:     halftone.RampField(rampW, rampH),
		Screen:    halftone.NewScreen(screenLPI, 45),
		Ink:       ink,
		DotGain:   0.1,
		Transform: halftone.Transform{},
	}
}

func renderRamp(path string) error {
	r := newRenderer(pixelsPerMM)
	body := r.Render(mm(rampW), mm(rampH), []halftone.Surface{rampSurface()})

	// The red frame marks the exact physical region shown enlarged elsewhere.
	frameX, frameY := mm(zoomRegionX), mm(zoomRegionY)
	frameW, frameH := mm(zoomRegionSize), mm(zoomRegionSize)
	drawFrame(body, frameX, frameY, frameW, frameH)

	return savePNG(path, titledCanvas(body, "GRAYSCALE RAMP - 40 LPI - 45 DEG SCREEN"))
}

const (
	zoomRegionSize = 8.0
	zoomRegionX    = 46.0
	zoomRegionY    = 10.0
)

func renderMagnifier(path string) error {
	surf := rampSurface()

	// Panel A: the region at normal raster resolution.
	normal := newRenderer(pixelsPerMM).
		RenderWindow(zoomRegionX, zoomRegionY, zoomRegionSize, zoomRegionSize,
			[]halftone.Surface{surf})

	// Panel B: the same physical millimetre window at 4x raster resolution.
	// Dot pitch in millimetres is identical; only pixel sampling is finer.
	zoomed := newRenderer(zoomPPM).
		RenderWindow(zoomRegionX, zoomRegionY, zoomRegionSize, zoomRegionSize,
			[]halftone.Surface{surf})

	panelW := normal.Bounds().Dx()
	zoomW := zoomed.Bounds().Dx()
	gap := mm(2)
	bodyW := gap*3 + panelW + zoomW
	panelH := normal.Bounds().Dy()
	if h := zoomed.Bounds().Dy(); h > panelH {
		panelH = h
	}
	bodyH := panelH + 26 + gap*2
	body := image.NewNRGBA(image.Rect(0, 0, bodyW, bodyH))
	fill(body, paperNRGBA())
	paste(body, normal, gap, gap+26)
	paste(body, zoomed, gap*2+panelW, gap+26)
	font.DrawString(body, gap, gap+6, 2, "1X RASTER", text)
	font.DrawString(body, gap*2+panelW, gap+6, 1, "4X RASTER SAME 8MM WINDOW", text)

	return savePNG(path, titledCanvas(body, "LOCAL MAGNIFIER - SAME 8MM WINDOW"))
}

// drawFrame paints a one-millimetre red rectangle border.
func drawFrame(img *image.NRGBA, x, y, w, h int) {
	t := mm(0.35)
	drawRect(img, x, y, w, t, frame)
	drawRect(img, x, y+h-t, w, t, frame)
	drawRect(img, x, y, t, h, frame)
	drawRect(img, x+w-t, y, t, h, frame)
}
