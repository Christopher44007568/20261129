package main

import (
	"image"
	"image/png"
	"os"
)

func toImage(fb *Framebuffer) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fb.W, fb.H))
	for i := 0; i < fb.W*fb.H; i++ {
		img.Pix[i*4+0] = fb.RGB[i*3+0]
		img.Pix[i*4+1] = fb.RGB[i*3+1]
		img.Pix[i*4+2] = fb.RGB[i*3+2]
		img.Pix[i*4+3] = 255
	}
	return img
}

// downscaleArea produces a width/height-divided image using box averaging.
func downscaleArea(src *Framebuffer, factor int) *image.RGBA {
	w, h := src.W/factor, src.H/factor
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	area := float64(factor * factor)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b float64
			for dy := 0; dy < factor; dy++ {
				for dx := 0; dx < factor; dx++ {
					si := ((y*factor+dy)*src.W + (x*factor + dx)) * 3
					r += float64(src.RGB[si])
					g += float64(src.RGB[si+1])
					b += float64(src.RGB[si+2])
				}
			}
			di := (y*w + x) * 4
			dst.Pix[di+0] = clampByte(r / area)
			dst.Pix[di+1] = clampByte(g / area)
			dst.Pix[di+2] = clampByte(b / area)
			dst.Pix[di+3] = 255
		}
	}
	return dst
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
