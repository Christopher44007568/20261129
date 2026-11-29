package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// SavePNG encodes an image to path using only the standard library.
func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// DrawDisc paints a filled disc; occluded points are skipped by the z-buffer.
func (fb *Framebuffer) DrawDisc(center screenPoint, radius int, col RGB) {
	f := fb.f
	cx, cy := int(math.Round(center.sx)), int(math.Round(center.sy))
	r2 := radius * radius
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > r2 || x < 0 || y < 0 || x >= f.width || y >= f.height {
				continue
			}
			idx := y*f.width + x
			if center.camZ <= f.depth[idx] {
				f.depth[idx] = center.camZ
				f.buf[idx] = col
			}
		}
	}
}

// DrawScreenRect paints an axis-aligned rectangle in screen space (legends).
func (fb *Framebuffer) DrawScreenRect(x0, y0, w, h int, col RGB) {
	f := fb.f
	for y := y0; y < y0+h && y < f.height; y++ {
		for x := x0; x < x0+w && x < f.width; x++ {
			if x < 0 || y < 0 {
				continue
			}
			f.buf[y*f.width+x] = col
		}
	}
}

// ComposeSideBySide joins two equal-height images with a divider.
func ComposeSideBySide(left, right *image.RGBA, divider int) *image.RGBA {
	h := left.Bounds().Dy()
	w := left.Bounds().Dx() + divider + right.Bounds().Dx()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < left.Bounds().Dx(); x++ {
			out.Set(x, y, left.At(x, y))
		}
		for x := 0; x < right.Bounds().Dx(); x++ {
			out.Set(left.Bounds().Dx()+divider+x, y, right.At(x, y))
		}
	}
	return out
}

// DiffImage returns a black image with red pixels where inputs differ, plus
// the count of differing pixels and the maximum per-channel delta.
func DiffImage(a, b *image.RGBA) (*image.RGBA, int, int) {
	rect := a.Bounds()
	out := image.NewRGBA(rect)
	diffCount := 0
	maxDelta := 0
	red := color.RGBA{R: 255, G: 40, B: 40, A: 255}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ca := a.RGBAAt(x, y)
			cb := b.RGBAAt(x, y)
			d := absInt(int(ca.R) - int(cb.R))
			d = max(d, absInt(int(ca.G)-int(cb.G)))
			d = max(d, absInt(int(ca.B)-int(cb.B)))
			if d > 0 {
				diffCount++
				maxDelta = max(maxDelta, d)
				out.SetRGBA(x, y, red)
			}
		}
	}
	return out, diffCount, maxDelta
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
