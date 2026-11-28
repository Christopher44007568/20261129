package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

var (
	colOK      = color.RGBA{0x3C, 0xB0, 0x5A, 0xFF} // green
	colWarning = color.RGBA{0xE6, 0xA2, 0x2E, 0xFF} // amber
	colError   = color.RGBA{0xD9, 0x3B, 0x3B, 0xFF} // red
	colText    = color.RGBA{0xEC, 0xEC, 0xEE, 0xFF}
	colDim     = color.RGBA{0x9A, 0x9D, 0xA3, 0xFF}
)

func statusColor(s Status) color.RGBA {
	switch s {
	case StatusError:
		return colError
	case StatusWarning:
		return colWarning
	}
	return colOK
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func blendRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA, alpha float64) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if !image.Pt(x, y).In(img.Bounds()) {
				continue
			}
			o := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				uint8(float64(o.R)*(1-alpha) + float64(c.R)*alpha),
				uint8(float64(o.G)*(1-alpha) + float64(c.G)*alpha),
				uint8(float64(o.B)*(1-alpha) + float64(c.B)*alpha),
				255,
			})
		}
	}
}

func drawBorder(img *image.RGBA, c color.RGBA, thick int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	for t := 0; t < thick; t++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, t, c)
			img.SetRGBA(x, h-1-t, c)
		}
		for y := 0; y < h; y++ {
			img.SetRGBA(t, y, c)
			img.SetRGBA(w-1-t, y, c)
		}
	}
}

// drawIcon renders a small vector badge for each issue code at top-right.
func drawIcon(img *image.RGBA, x, y, r int, code string, c color.RGBA) {
	cx, cy := x+r, y+r
	// filled circle
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r && image.Pt(cx+dx, cy+dy).In(img.Bounds()) {
				img.SetRGBA(cx+dx, cy+dy, c)
			}
		}
	}
	white := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	switch code {
	case "NRM":
		// zig-zag arrow: broken normal
		drawText(img, x+2, y+2, "N", 1, white)
	case "UV":
		drawText(img, x+1, y+2, "UV", 1, white)
	case "MAT":
		// mini checkerboard
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if (i+j)%2 == 0 {
					fillRect(img, x+2+i*2, y+2+j*2, x+4+i*2, y+4+j*2, white)
				}
			}
		}
	case "SCALE":
		drawText(img, x+2, y+2, "S", 1, white)
	default:
		drawText(img, x+2, y+2, "!", 1, white)
	}
}

// drawScaleBar renders a metric reference bar whose pixel length is
// proportional to the asset's real-world size, plus tick marks.
func drawScaleBar(img *image.RGBA, a Asset, size int) {
	// asset occupies ~2*radius of frame; frame covers 2*margin world units
	// after normalisation, so 1 world unit ~= size/(2*margin) px.
	const margin = 1.18
	pxPerUnit := float64(size) / (2 * margin)
	// asset's normalised radius corresponds to MaxDimMeters/2 at most;
	// world units here are fractions of the bounding radius.
	metersPerUnit := a.MaxDimMeters / 2.0
	if metersPerUnit <= 0 {
		metersPerUnit = 1
	}
	// pick a nice reference length: 0.1, 0.2, 0.5, 1, 2, 5, 10 ...
	ref := math.Pow(10, math.Floor(math.Log10(a.MaxDimMeters)))
	for _, m := range []float64{1, 2, 5, 10} {
		if ref*m <= a.MaxDimMeters*0.9 {
			ref *= m
		}
	}
	barPx := int(ref / metersPerUnit * pxPerUnit)
	if barPx < 8 {
		barPx = 8
	}
	if maxBar := size - 90; barPx > maxBar {
		barPx = maxBar
	}
	x0 := 10
	y := size - 16
	fillRect(img, x0, y, x0+barPx, y+3, colText)
	// ticks at both ends and midpoint
	for _, tx := range []int{x0, x0 + barPx/2, x0 + barPx} {
		fillRect(img, tx, y-3, tx+1, y+6, colText)
	}
	label := fmt.Sprintf("%gm", ref)
	drawText(img, x0+barPx+6, y-3, label, 1, colText)
}

// Overlay decorates a rendered thumbnail with status colour, icons,
// scale reference and captions.
func Overlay(img *image.RGBA, a Asset, issues []Issue, size int) {
	st := statusOf(issues)
	sc := statusColor(st)

	drawBorder(img, sc, 3)
	// status tint strip at top
	blendRect(img, 3, 3, size-3, 20, sc, 0.35)

	drawText(img, 8, 8, a.Name, 1, colText)

	// issue badges, top-right
	seen := map[string]bool{}
	bx := size - 16
	for _, is := range issues {
		if seen[is.Code] {
			continue
		}
		seen[is.Code] = true
		ic := colWarning
		if is.Sev == SevError {
			ic = colError
		}
		drawIcon(img, bx-6, 5, 6, is.Code, ic)
		bx -= 15
	}

	drawScaleBar(img, a, size)

	// bottom caption: status word
	word := "OK"
	if st == StatusWarning {
		word = "WARN"
	} else if st == StatusError {
		word = "ERROR"
	}
	tw := textWidth(word, 1)
	drawText(img, size-tw-8, size-12, word, 1, sc)
}
