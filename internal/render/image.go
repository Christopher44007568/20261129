package render

import (
	"image"
	"image/color"

	"gamutmap/internal/colorfx"
	"gamutmap/internal/scene"
)

// Render produces the simulated display image for the given scene.
func (r *Renderer) Render(sc *scene.Scene) *image.RGBA {
	w, h := sc.Width(), sc.Height()
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Supersample down: average each 2x2 block in encoded space. The key
	// samples keep their fixed encoding, so a fully-covered key block is
	// byte-identical on both displays.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sum [3]int
			for dy := 0; dy < sc.Scale; dy++ {
				for dx := 0; dx < sc.Scale; dx++ {
					p := sc.Pix[(y*sc.Scale+dy)*sc.W+(x*sc.Scale+dx)]
					var e Encoded
					if p.Layer.IsKey() {
						e = r.processKey(p)
					} else {
						e = r.processBackground(p)
					}
					sum[0] += int(e.R)
					sum[1] += int(e.G)
					sum[2] += int(e.B)
				}
			}
			n := sc.Scale * sc.Scale
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(sum[0] / n),
				G: uint8(sum[1] / n),
				B: uint8(sum[2] / n),
				A: 255,
			})
		}
	}

	r.drawHeader(img)
	r.drawLegend(img, sc)
	return img
}

func (r *Renderer) drawHeader(img *image.RGBA) {
	w := img.Bounds().Dx()
	for y := 0; y < headerH; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 24, G: 28, B: 36, A: 255})
		}
	}
	label := r.headerText()
	drawText(img, 16, (headerH-glyphH*2)/2, label, 2, color.RGBA{R: 236, G: 240, B: 245, A: 255})
}

func (r *Renderer) headerText() string {
	if r.display.Gamut == colorfx.Rec2020Gamut {
		return "WIDE GAMUT REC2020 / 600 NIT"
	}
	return "STANDARD SRGB / 100 NIT"
}

// drawLegend adds swatches plus a highlight ramp so the tone and gamut
// differences between panels are visible.
func (r *Renderer) drawLegend(img *image.RGBA, sc *scene.Scene) {
	const px, py, pw, ph = 16, headerH + 12, 196, 150
	for y := py; y < py+ph; y++ {
		for x := px; x < px+pw; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 248, G: 246, B: 240, A: 255})
		}
	}

	// Key color swatches (fixed encoded values, identical on both panels).
	swatch(img, px+12, py+14, 22, 22, color.RGBA{
		R: scene.RouteCoreColor.EncodedR,
		G: scene.RouteCoreColor.EncodedG,
		B: scene.RouteCoreColor.EncodedB, A: 255})
	swatch(img, px+12, py+44, 22, 22, color.RGBA{
		R: scene.WarningFillColor.EncodedR,
		G: scene.WarningFillColor.EncodedG,
		B: scene.WarningFillColor.EncodedB, A: 255})
	drawText(img, px+44, py+18, "ROUTE", 1, color.RGBA{R: 30, G: 34, B: 42, A: 255})
	drawText(img, px+44, py+48, "WARN", 1, color.RGBA{R: 30, G: 34, B: 42, A: 255})

	// Highlight ramp: 100 -> 600 nits through the panel tone curve.
	rampX, rampY, rampW := px+12, py+84, pw-24
	for i := 0; i < rampW; i++ {
		nits := 100.0 + (600.0-100.0)*float64(i)/float64(rampW-1)
		norm := nits / colorfx.SDRWhiteNits
		mapped := r.curve.Apply(norm)
		v := colorfx.Encode8Bit(mapped)
		for y := rampY; y < rampY+18; y++ {
			img.SetRGBA(rampX+i, y, color.RGBA{R: v, G: v, B: v, A: 255})
		}
	}
	drawText(img, px+12, py+108, "100 NIT", 1, color.RGBA{R: 30, G: 34, B: 42, A: 255})
	drawText(img, px+128, py+108, "600", 1, color.RGBA{R: 30, G: 34, B: 42, A: 255})

	// Gamut swatches: the wide-gamut accents after panel mapping.
	r.drawAccentSwatch(img, px+12, py+128, scene.LayerNeonTeal, sc)
	r.drawAccentSwatch(img, px+70, py+128, scene.LayerNeonMagenta, sc)
}

func (r *Renderer) drawAccentSwatch(img *image.RGBA, x, y int, layer scene.Layer, sc *scene.Scene) {
	// Find a representative sample of the requested layer from the scene.
	var p scene.Pixel
	found := false
	for i := range sc.Pix {
		if sc.Pix[i].Layer == layer {
			p = sc.Pix[i]
			found = true
			break
		}
	}
	if !found {
		return
	}
	e := r.processBackground(p)
	swatch(img, x, y, 40, 16, color.RGBA{R: e.R, G: e.G, B: e.B, A: 255})
}

func swatch(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			img.SetRGBA(xx, yy, c)
		}
	}
}

func drawText(img *image.RGBA, x, y int, s string, scale int, c color.RGBA) {
	cx := x
	for _, r := range s {
		glyph, ok := font5x7[r]
		if !ok {
			glyph = font5x7[' ']
		}
		for gy := 0; gy < glyphH; gy++ {
			for gx := 0; gx < glyphW; gx++ {
				if glyph[gy][gx] != '#' {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						img.SetRGBA(cx+gx*scale+sx, y+gy*scale+sy, c)
					}
				}
			}
		}
		cx += (glyphW + 1) * scale
	}
}
