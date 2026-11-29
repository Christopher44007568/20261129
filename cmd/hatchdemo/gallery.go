package main

import (
	"image"
	"image/color"
	"math"
)

type panel struct {
	name, title, note string
}

func buildGallery(images map[string]image.Image) *image.RGBA {
	const (
		panelW  = 600
		panelH  = 480
		margin  = 36
		gutter  = 24
		header  = 100
		caption = 58
		footer  = 48
	)
	width := margin*2 + panelW*3 + gutter*2
	height := header + panelH + caption + footer
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	bg := color.RGBA{233, 226, 210, 255}
	ink := color.RGBA{43, 39, 34, 255}
	muted := color.RGBA{102, 94, 82, 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dst.SetRGBA(x, y, bg)
		}
	}

	title := "DUAL-CONSTRAINED CROSS-HATCHING"
	drawText(dst, margin, 24, title, 4, ink)
	subtitle := "WORLD-SCALE PHASE  /  SCREEN-DERIVATIVE BAND LIMIT"
	drawText(dst, margin, 64, subtitle, 2, muted)
	drawText(dst, width-margin-textWidth("GO / STDLIB", 2), 64, "GO / STDLIB", 2, muted)

	panels := []panel{
		{"sphere", "01  SPHERE", "WORLD ANCHOR / CONTINUOUS LOD"},
		{"cloth", "02  CLOTH FOLDS", "FORESHORTENING / DERIVATIVE AA"},
		{"plate", "03  ROTATING PLATE", "ROTATION-LOCKED HATCH FRAME"},
	}
	for i, p := range panels {
		src, ok := images[p.name]
		if !ok {
			continue
		}
		x := margin + i*(panelW+gutter)
		y := header
		drawBilinear(dst, x, y, src, panelW, panelH)
		strokeRect(dst, x-1, y-1, x+panelW, y+panelH, ink)
		drawText(dst, x, y+panelH+20, p.title, 3, ink)
		drawText(dst, x, y+panelH+43, p.note, 2, muted)
	}

	footerY := header + panelH + caption + 16
	drawText(dst, margin, footerY, "WORLD-SPACE LINES STAY PUT WHILE THE CAMERA MOVES", 2, ink)
	right := "NO FIXED SCREEN TEXTURE"
	drawText(dst, width-margin-textWidth(right, 2), footerY, right, 2, muted)
	return dst
}

func strokeRect(dst *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for x := x0; x <= x1; x++ {
		dst.SetRGBA(x, y0, c)
		dst.SetRGBA(x, y1, c)
	}
	for y := y0; y <= y1; y++ {
		dst.SetRGBA(x0, y, c)
		dst.SetRGBA(x1, y, c)
	}
}

func drawBilinear(dst *image.RGBA, ox, oy int, src image.Image, w, h int) {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	for y := 0; y < h; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(math.Floor(fy))
		ty := fy - float64(y0)
		for x := 0; x < w; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(math.Floor(fx))
			tx := fx - float64(x0)
			c00 := sampleClamped(src, b.Min.X+x0, b.Min.Y+y0)
			c10 := sampleClamped(src, b.Min.X+x0+1, b.Min.Y+y0)
			c01 := sampleClamped(src, b.Min.X+x0, b.Min.Y+y0+1)
			c11 := sampleClamped(src, b.Min.X+x0+1, b.Min.Y+y0+1)
			r := blend2x2(c00.R, c10.R, c01.R, c11.R, tx, ty)
			g := blend2x2(c00.G, c10.G, c01.G, c11.G, tx, ty)
			bl := blend2x2(c00.B, c10.B, c01.B, c11.B, tx, ty)
			dst.SetRGBA(ox+x, oy+y, color.RGBA{r, g, bl, 255})
		}
	}
}

func sampleClamped(src image.Image, x, y int) color.RGBA {
	b := src.Bounds()
	x = int(math.Max(float64(b.Min.X), math.Min(float64(b.Max.X-1), float64(x))))
	y = int(math.Max(float64(b.Min.Y), math.Min(float64(b.Max.Y-1), float64(y))))
	r, g, bl, a := src.At(x, y).RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)}
}

func blend2x2(a, b, c, d uint8, tx, ty float64) uint8 {
	top := float64(a)*(1-tx) + float64(b)*tx
	bot := float64(c)*(1-tx) + float64(d)*tx
	return uint8(math.Round(top*(1-ty) + bot*ty))
}
