package main

import (
	"image"
	"image/color"
	"image/draw"
)

func makeContactSheet(frames []*image.RGBA, outW, outH int) *image.RGBA {
	const gap = 12
	w := outW / 2
	h := outH / 2
	sheet := image.NewRGBA(image.Rect(0, 0, w*len(frames)+gap*(len(frames)+1), h+gap*2))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{C: color.RGBA{28, 28, 32, 255}},
		image.Point{}, draw.Src)
	for i, frame := range frames {
		small := boxResize(frame, w, h)
		r := image.Rect(gap+i*(w+gap), gap, gap+i*(w+gap)+w, gap+h)
		draw.Draw(sheet, r, small, image.Point{}, draw.Src)
	}
	return sheet
}

func boxResize(src *image.RGBA, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, (y+1)*sh/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, (x+1)*sw/w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, b, a, n uint32
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					off := src.PixOffset(sx, sy)
					r += uint32(src.Pix[off])
					g += uint32(src.Pix[off+1])
					b += uint32(src.Pix[off+2])
					a += uint32(src.Pix[off+3])
					n++
				}
			}
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(r / n), G: uint8(g / n),
				B: uint8(b / n), A: uint8(a / n),
			})
		}
	}
	return out
}
