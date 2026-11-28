package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

const (
	imgW   = 480
	imgH   = 360
	frames = 3
	outDir = "out"
)

func toImage(pix []Color, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := pix[y*w+x].Clamp()
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(c.R*255 + 0.5),
				G: uint8(c.G*255 + 0.5),
				B: uint8(c.B*255 + 0.5),
				A: 255,
			})
		}
	}
	return img
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// zoomComposite builds a side-by-side magnified crop: original | watercolor.
func zoomComposite(orig, wc []Color, w, h, cx, cy, cw, ch, scale int) *image.RGBA {
	gap := 6
	outW := cw*scale*2 + gap
	outH := ch * scale
	img := image.NewRGBA(image.Rect(0, 0, outW, outH))
	for y := 0; y < outH; y++ {
		for x := 0; x < outW; x++ {
			img.SetRGBA(x, y, color.RGBA{40, 40, 40, 255})
		}
	}
	blit := func(src []Color, ox int) {
		for y := 0; y < ch*scale; y++ {
			for x := 0; x < cw*scale; x++ {
				sx := cx + x/scale
				sy := cy + y/scale
				c := src[sy*w+sx].Clamp()
				img.SetRGBA(ox+x, y, color.RGBA{
					R: uint8(c.R*255 + 0.5),
					G: uint8(c.G*255 + 0.5),
					B: uint8(c.B*255 + 0.5),
					A: 255,
				})
			}
		}
	}
	blit(orig, 0)
	blit(wc, cw*scale+gap)
	return img
}

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	for f := 0; f < frames; f++ {
		cam := cameraPath(f)
		buf := Render(cam, imgW, imgH)
		wc := Watercolor(buf)

		origPath := filepath.Join(outDir, fmt.Sprintf("frame%d_original.png", f))
		wcPath := filepath.Join(outDir, fmt.Sprintf("frame%d_watercolor.png", f))
		if err := savePNG(origPath, toImage(buf.Col, imgW, imgH)); err != nil {
			panic(err)
		}
		if err := savePNG(wcPath, toImage(wc, imgW, imgH)); err != nil {
			panic(err)
		}
		if f == 0 {
			zoom := zoomComposite(buf.Col, wc, imgW, imgH, 150, 120, 90, 68, 4)
			if err := savePNG(filepath.Join(outDir, "frame0_zoom.png"), zoom); err != nil {
				panic(err)
			}
		}
		fmt.Println("wrote", origPath, "and", wcPath)
	}
}
