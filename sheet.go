package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

// toImage converts a linear float buffer to an 8-bit image.
func toImage(buf []Vec3, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range buf {
		// Reinhard tone map for the final beauty pass only.
		r, g, b := toRGB(rgb(c.X/(1+c.X), c.Y/(1+c.Y), c.Z/(1+c.Z)))
		img.Pix[i*4+0] = r
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = b
		img.Pix[i*4+3] = 255
	}
	return img
}

func blit(dst, src *image.RGBA, x, y int) {
	for sy := 0; sy < src.Rect.Dy(); sy++ {
		for sx := 0; sx < src.Rect.Dx(); sx++ {
			di := dst.PixOffset(x+sx, y+sy)
			si := src.PixOffset(sx, sy)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if x < 0 || y < 0 || x >= img.Rect.Dx() || y >= img.Rect.Dy() {
				continue
			}
			i := img.PixOffset(x, y)
			img.Pix[i+0], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
		}
	}
}

func savePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}

var (
	sheetBG    = color.RGBA{10, 16, 22, 255}
	sheetPanel = color.RGBA{16, 24, 31, 255}
	textHi     = color.RGBA{225, 232, 240, 255}
	textLo     = color.RGBA{140, 150, 160, 255}
)

// featPixel maps a feature record to a display color per map kind.
const (
	mapWeights = iota
	mapCorrection
	mapBoundary
)

func featColor(f Feat, kind int) Vec3 {
	if !f.Reflective {
		return rgb(0.05, 0.07, 0.09)
	}
	switch kind {
	case mapWeights:
		// R = probe A, G = probe B, B = env fallback.
		return rgb(f.WA, f.WB, f.WEnv)
	case mapCorrection:
		if f.RejectA || f.RejectB {
			return rgb(0.9, 0.1, 0.8) // magenta: rejected ray
		}
		v := f.Correction
		return rgb(v, v*0.95, v*0.75)
	case mapBoundary:
		// teal = boundary blend zone, blue = env fallback share.
		return rgb(0.15*f.WEnv, f.Boundary, 0.9*f.WEnv+0.25*f.Boundary)
	}
	return Vec3{}
}

// featImage renders a feature map for one eye.
func featImage(feats []Feat, w, h, kind int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, f := range feats {
		r, g, b := toRGB(featColor(f, kind))
		img.Pix[i*4+0] = r
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = b
		img.Pix[i*4+3] = 255
	}
	return img
}

// deltaImage visualizes per-eye weight disagreement (stereo stability).
func deltaImage(fl, fr []Feat, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range fl {
		d := abs3(fl[i].WA-fr[i].WA) + abs3(fl[i].WB-fr[i].WB) + abs3(fl[i].WEnv-fr[i].WEnv)
		v := saturate(d * 2.5)
		var c Vec3
		if !fl[i].Reflective && !fr[i].Reflective {
			c = rgb(0.05, 0.07, 0.09)
		} else {
			c = rgb(v, v*0.85, v*0.6)
		}
		r, g, b := toRGB(c)
		img.Pix[i*4+0] = r
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = b
		img.Pix[i*4+3] = 255
	}
	return img
}

func abs3(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
