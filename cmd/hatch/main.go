package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
)

const (
	fullW  = 960
	fullH  = 640
	rimSS  = 2
	outDir = "out"
)

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	sc := buildScene()
	cams := buildCameras()

	var sheets []image.Image
	for _, cs := range cams {
		// Supersampled render at 2x, then box-filtered to all delivery sizes.
		// Hatch metrics are expressed in output pixels, so the primary marks
		// survive downscaling and stay legible at half and quarter sizes.
		ssW, ssH := fullW*2, fullH*2
		ssCam := cs.Camera
		fb := newFramebuffer(ssW, ssH)
		renderGBuffer(fb, ssCam, sc)
		fld := buildField(fb, ssCam)
		worldPerPixel := pixelWorldScale(ssCam, ssW, ssH) / 2
		renderStrokes(fb, fld, ssCam, rimSS, worldPerPixel)

		full := downscaleArea(fb, 2)
		half := downscaleArea(fb, 4)
		quarter := downscaleArea(fb, 8)
		dbg := debugField(fb, fld)

		paths := map[string]image.Image{
			cs.Name + "_full.png":        full,
			cs.Name + "_half.png":        half,
			cs.Name + "_quarter.png":     quarter,
			cs.Name + "_field_debug.png": dbg,
		}
		for name, img := range paths {
			if err := writePNG(filepath.Join(outDir, name), img); err != nil {
				log.Fatal(err)
			}
		}
		sheets = append(sheets, half)
		fmt.Printf("rendered %s: full=%dx%d half=%dx%d quarter=%dx%d\n",
			cs.Name, full.Bounds().Dx(), full.Bounds().Dy(),
			half.Bounds().Dx(), half.Bounds().Dy(),
			quarter.Bounds().Dx(), quarter.Bounds().Dy())
	}

	if err := writeContactSheet(filepath.Join(outDir, "contact_sheet_half.png"), sheets); err != nil {
		log.Fatal(err)
	}
}

// pixelWorldScale returns the world-space length represented by one pixel
// along the camera right/up axes at the focal plane.
func pixelWorldScale(cam Camera, w, h int) float64 {
	aspect := float64(w) / float64(h)
	// ndc range is [-aspect,aspect] horizontally and [-1,1] vertically.
	// A ray direction is (Forward*Focal + ndcX*Right + ndcY*Up); the
	// projected plane at distance Focal spans ndc units, so one pixel maps
	// to 2*aspect/w (horizontal) or 2/h (vertical) world units there.
	_ = cam
	return 2 * aspect / float64(w)
}

func writeContactSheet(path string, imgs []image.Image) error {
	gap := 6
	w := imgs[0].Bounds().Dx()*len(imgs) + gap*(len(imgs)-1)
	h := imgs[0].Bounds().Dy()
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			di := (y*w + x) * 4
			sheet.Pix[di+0] = 0x1b
			sheet.Pix[di+1] = 0x1b
			sheet.Pix[di+2] = 0x1b
			sheet.Pix[di+3] = 255
		}
	}
	for i, im := range imgs {
		offX := i * (imgs[0].Bounds().Dx() + gap)
		b := im.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, _ := im.At(x, y).RGBA()
				sheet.Set(offX+x-b.Min.X, y-b.Min.Y, color.RGBA{
					R: byte(r >> 8), G: byte(g >> 8), B: byte(bl >> 8), A: 255,
				})
			}
		}
	}
	return writePNG(path, sheet)
}
