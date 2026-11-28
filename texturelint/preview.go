package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

func rgbaN(r, g, b, a uint32) color.NRGBA {
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

// checkerboard paints a background so alpha problems stay visible.
func checkerboard(w, h, cell int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(200)
			if (x/cell+y/cell)%2 == 0 {
				v = 120
			}
			img.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
		}
	}
	return img
}

// composite draws src over dst at (ox,oy) honoring per-pixel alpha.
func composite(dst *image.NRGBA, src image.Image, ox, oy int) {
	sb := src.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		for x := 0; x < sb.Dx(); x++ {
			s := color.NRGBAModel.Convert(src.At(sb.Min.X+x, sb.Min.Y+y)).(color.NRGBA)
			dx, dy := ox+x, oy+y
			if dx < 0 || dy < 0 || dx >= dst.Bounds().Dx() || dy >= dst.Bounds().Dy() {
				continue
			}
			d := dst.NRGBAAt(dx, dy)
			a := uint32(s.A)
			ia := 255 - a
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8((uint32(s.R)*a + uint32(d.R)*ia) / 255),
				G: uint8((uint32(s.G)*a + uint32(d.G)*ia) / 255),
				B: uint8((uint32(s.B)*a + uint32(d.B)*ia) / 255),
				A: 255,
			})
		}
	}
}

// nearestScale scales src to (w,h) with nearest-neighbor sampling.
func nearestScale(src image.Image, w, h int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			sy := sb.Min.Y + y*sb.Dy()/h
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// renderContactSheet lays all mip levels out horizontally at native size on a
// checkerboard, so alpha and per-level degradation are easy to eyeball.
func renderContactSheet(levels []image.Image, path string) error {
	totalW, maxH := 0, 0
	for _, lv := range levels {
		b := lv.Bounds()
		totalW += b.Dx() + 8
		if b.Dy() > maxH {
			maxH = b.Dy()
		}
	}
	if totalW == 0 {
		return nil
	}
	sheet := checkerboard(totalW, maxH+16, 8)
	x := 4
	for _, lv := range levels {
		composite(sheet, lv, x, 8)
		x += lv.Bounds().Dx() + 8
	}
	return savePNG(sheet, path)
}

// renderMaterialPreview simulates a distant surface: the left half samples
// the base level directly (aliased, shimmers in motion), the right half
// samples the mip level matching the minification factor (stable).
func renderMaterialPreview(levels []image.Image, path string, outW, outH int) error {
	base := levels[0]
	// Pick the mip level whose width is closest to the target width.
	target := outW / 2
	best := levels[len(levels)-1]
	for _, lv := range levels {
		if lv.Bounds().Dx() >= target {
			best = lv
		}
	}
	canvas := checkerboard(outW, outH, 8)
	naive := nearestScale(base, target, outH)
	mipped := nearestScale(best, target, outH)
	composite(canvas, naive, 0, 0)
	composite(canvas, mipped, target, 0)
	// Divider line between naive (left) and mip-mapped (right) halves.
	for y := 0; y < outH; y++ {
		canvas.SetNRGBA(target, y, color.NRGBA{255, 64, 64, 255})
	}
	return savePNG(canvas, path)
}

func savePNG(img image.Image, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
