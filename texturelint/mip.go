package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

// buildMipChain returns level 0 (the untouched base image) plus generated
// levels. The base level is never resampled: generation only reads from it.
func buildMipChain(base image.Image) []image.Image {
	levels := []image.Image{base}
	prev := toNRGBA(base)
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	for w > 1 || h > 1 {
		nw, nh := w/2, h/2
		if nw < 1 {
			nw = 1
		}
		if nh < 1 {
			nh = 1
		}
		next := downsample2x(prev, nw, nh)
		levels = append(levels, next)
		prev = next
		w, h = nw, nh
	}
	return levels
}

// downsample2x averages each 2x2 source block (box filter). Edge texels of
// odd-sized sources are duplicated so NPOT chains still terminate at 1x1.
func downsample2x(src *image.NRGBA, w, h int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a uint32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					sx, sy := 2*x+dx, 2*y+dy
					if sx >= sb.Dx() {
						sx = sb.Dx() - 1
					}
					if sy >= sb.Dy() {
						sy = sb.Dy() - 1
					}
					c := src.NRGBAAt(sx+sb.Min.X, sy+sb.Min.Y)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
					a += uint32(c.A)
				}
			}
			dst.SetNRGBA(x, y, rgbaN(r>>2, g>>2, b>>2, a>>2))
		}
	}
	return dst
}

func toNRGBA(src image.Image) *image.NRGBA {
	if n, ok := src.(*image.NRGBA); ok {
		return n
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// writeMipChain saves every level as level_XX_WxH.png under dir. Level 0 is
// re-encoded losslessly from the decoded base pixels, never rescaled.
func writeMipChain(levels []image.Image, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, lv := range levels {
		b := lv.Bounds()
		name := fmt.Sprintf("level_%02d_%dx%d.png", i, b.Dx(), b.Dy())
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		err = png.Encode(f, lv)
		f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// padToPow2 returns a copy of img centered on a transparent next-PoT canvas.
// Used only for the opt-in NPOT preview fallback; the source file is untouched.
func padToPow2(img image.Image) (*image.NRGBA, bool) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	nw, nh := nextPow2(w), nextPow2(h)
	if nw == w && nh == h {
		return nil, false
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	draw.Draw(dst, image.Rect(0, 0, w, h), img, b.Min, draw.Src)
	return dst, true
}
