package main

import (
	"halftone/font"
	"halftone/halftone"
	"image"
)

const (
	panelMM   = 10.0
	panelTone = 0.5
	labelH    = 22
)

func renderFrequency(path string) error {
	field := halftone.UniformField(panelMM, panelMM, panelTone)

	// Correct engine: the screen lives in millimetres.
	correct1 := newRenderer(pixelsPerMM).Render(
		mm(panelMM), mm(panelMM),
		[]halftone.Surface{{
			Field:   field,
			Screen:  halftone.NewScreen(screenLPI, 45),
			Ink:     ink,
			DotGain: 0,
		}})
	correct3 := newRenderer(zoomPPM).Render(
		int(panelMM*zoomPPM), int(panelMM*zoomPPM),
		[]halftone.Surface{{
			Field:   field,
			Screen:  halftone.NewScreen(screenLPI, 45),
			Ink:     ink,
			DotGain: 0,
		}})

	// Incorrect reference: the same pixel pitch at every zoom level, so the
	// physical frequency changes when the display scale changes.
	naive1 := halftone.NewNaiveRenderer(paper, pixelsPerMM,
		pixelsPerMM*0.635, 45, subSamples).
		RenderNaive(mm(panelMM), mm(panelMM), halftone.Transform{}, field)
	naive3 := halftone.NewNaiveRenderer(paper, zoomPPM,
		pixelsPerMM*0.635, 45, subSamples).
		RenderNaive(int(panelMM*zoomPPM), int(panelMM*zoomPPM),
			halftone.Transform{}, field)

	// Normalize all four panels to the same on-screen width so the viewer
	// counts dots across equal areas: the physical engine keeps the count
	// constant while the screen-locked engine multiplies it.
	targetW := correct1.Bounds().Dx()
	panels := [4]*image.NRGBA{
		correct1,
		resizeWidth(correct3, targetW),
		naive1,
		resizeWidth(naive3, targetW),
	}
	return assembleFrequency(path, panels)
}

// resizeWidth scales an image to the given width using nearest-neighbour
// sampling, preserving the aspect ratio. It stays within the standard library.
func resizeWidth(src *image.NRGBA, targetW int) *image.NRGBA {
	b := src.Bounds()
	scale := float64(targetW) / float64(b.Dx())
	targetH := int(float64(b.Dy())*scale + 0.5)
	dst := image.NewNRGBA(image.Rect(0, 0, targetW, targetH))
	for y := 0; y < targetH; y++ {
		sy := int(float64(y) / scale)
		for x := 0; x < targetW; x++ {
			sx := int(float64(x) / scale)
			dst.SetNRGBA(x, y, src.NRGBAAt(b.Min.X+sx, b.Min.Y+sy))
		}
	}
	return dst
}

func assembleFrequency(path string, panels [4]*image.NRGBA) error {
	gap := mm(2)
	panelW := panels[0].Bounds().Dx()
	panelH := panels[0].Bounds().Dy()
	bodyW := gap*3 + panelW*2
	rowH := panelH + labelH
	bodyH := gap*3 + rowH*2
	body := image.NewNRGBA(image.Rect(0, 0, bodyW, bodyH))
	fill(body, paperNRGBA())

	positions := [4][2]int{
		{gap, gap + labelH},
		{gap*2 + panelW, gap + labelH},
		{gap, gap*2 + rowH + labelH},
		{gap*2 + panelW, gap*2 + rowH + labelH},
	}
	labels := [4]string{
		"CORRECT 12PX/MM",
		"CORRECT 48PX/MM",
		"LOCKED 12PX/MM",
		"LOCKED 48PX/MM",
	}
	for i, p := range panels {
		pos := positions[i]
		paste(body, p, pos[0], pos[1])
		font.DrawString(body, pos[0], pos[1]-16, 1, labels[i], text)
	}

	return savePNG(path, titledCanvas(body, "FIXED LPI VS SCREEN-LOCKED"))
}
