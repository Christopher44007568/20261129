package main

import (
	"image"
	"image/color"
)

func newCanvas(width, height int, bg color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fillRect(img, 0, 0, width, height, bg)
	return img
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	b := img.Bounds().Intersect(image.Rect(x, y, x+w, y+h))
	for py := b.Min.Y; py < b.Max.Y; py++ {
		i := img.PixOffset(b.Min.X, py)
		for px := b.Min.X; px < b.Max.X; px++ {
			img.Pix[i+0] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = c.A
			i += 4
		}
	}
}

func blendRect(img *image.RGBA, x, y, w, h int, c color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	b := img.Bounds().Intersect(image.Rect(x, y, x+w, y+h))
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			blendPixel(img, px, py, c, alpha)
		}
	}
}

func drawImageAt(dst, src *image.RGBA, x, y int) {
	b := src.Bounds()
	for sy := b.Min.Y; sy < b.Max.Y; sy++ {
		for sx := b.Min.X; sx < b.Max.X; sx++ {
			i := src.PixOffset(sx, sy)
			if src.Pix[i+3] == 0 {
				continue
			}
			alpha := float64(src.Pix[i+3]) / 255
			c := color.RGBA{
				R: src.Pix[i+0],
				G: src.Pix[i+1],
				B: src.Pix[i+2],
				A: 255,
			}
			blendPixel(dst, x+sx-b.Min.X, y+sy-b.Min.Y, c, alpha)
		}
	}
}

func drawNearestCrop(dst *image.RGBA, src *image.RGBA, crop image.Rectangle, x, y, size int) {
	crop = crop.Intersect(src.Bounds())
	if crop.Empty() || size <= 0 {
		return
	}
	for dy := 0; dy < size; dy++ {
		sy := crop.Min.Y + dy*crop.Dy()/size
		for dx := 0; dx < size; dx++ {
			sx := crop.Min.X + dx*crop.Dx()/size
			i := src.PixOffset(sx, sy)
			if src.Pix[i+3] == 0 {
				continue
			}
			alpha := float64(src.Pix[i+3]) / 255
			c := color.RGBA{
				R: src.Pix[i+0],
				G: src.Pix[i+1],
				B: src.Pix[i+2],
				A: 255,
			}
			blendPixel(dst, x+dx, y+dy, c, alpha)
		}
	}
}

func focusCrop(size int, focus point, cropSize int) image.Rectangle {
	oneOverDesign := float64(size) / designSize
	cx := focus.X * oneOverDesign
	cy := focus.Y * oneOverDesign
	x0 := int(roundHalf(cx - float64(cropSize)/2))
	y0 := int(roundHalf(cy - float64(cropSize)/2))
	x0 = maxInt(0, minInt(size-cropSize, x0))
	y0 = maxInt(0, minInt(size-cropSize, y0))
	return image.Rect(x0, y0, x0+cropSize, y0+cropSize)
}

func roundHalf(v float64) float64 {
	if v < 0 {
		return float64(int(v - 0.5))
	}
	return float64(int(v + 0.5))
}

func drawFocusCorners(img *image.RGBA, x, y, w, h, length int, c color.RGBA) {
	fillRect(img, x, y, length, 1, c)
	fillRect(img, x, y, 1, length, c)
	fillRect(img, x+w-length, y, length, 1, c)
	fillRect(img, x+w-1, y, 1, length, c)
	fillRect(img, x, y+h-1, length, 1, c)
	fillRect(img, x, y+h-length, 1, length, c)
	fillRect(img, x+w-length, y+h-1, length, 1, c)
	fillRect(img, x+w-1, y+h-length, 1, length, c)
}
