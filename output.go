package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func resizeImage(src image.Image, nw, nh int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, nw, nh))
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	for y := 0; y < nh; y++ {
		sy := (float64(y)+0.5)*float64(sh)/float64(nh) - 0.5
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		for x := 0; x < nw; x++ {
			sx := (float64(x)+0.5)*float64(sw)/float64(nw) - 0.5
			x0 := int(math.Floor(sx))
			fx := sx - float64(x0)
			r00, g00, b00, a00 := src.At(b.Min.X+clampInt(x0, 0, sw-1), b.Min.Y+clampInt(y0, 0, sh-1)).RGBA()
			r10, g10, b10, a10 := src.At(b.Min.X+clampInt(x0+1, 0, sw-1), b.Min.Y+clampInt(y0, 0, sh-1)).RGBA()
			r01, g01, b01, a01 := src.At(b.Min.X+clampInt(x0, 0, sw-1), b.Min.Y+clampInt(y0+1, 0, sh-1)).RGBA()
			r11, g11, b11, a11 := src.At(b.Min.X+clampInt(x0+1, 0, sw-1), b.Min.Y+clampInt(y0+1, 0, sh-1)).RGBA()
			r0 := lerp(float64(r00), float64(r10), fx)
			g0 := lerp(float64(g00), float64(g10), fx)
			b0 := lerp(float64(b00), float64(b10), fx)
			a0 := lerp(float64(a00), float64(a10), fx)
			r1 := lerp(float64(r01), float64(r11), fx)
			g1 := lerp(float64(g01), float64(g11), fx)
			b1 := lerp(float64(b01), float64(b11), fx)
			a1 := lerp(float64(a01), float64(a11), fx)
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(lerp(r0, r1, fy) / 257),
				G: uint8(lerp(g0, g1, fy) / 257),
				B: uint8(lerp(b0, b1, fy) / 257),
				A: uint8(lerp(a0, a1, fy) / 257),
			})
		}
	}
	return out
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func holesOverlay(src image.Image, valid []bool, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if valid[i] {
				img.Set(x, y, src.At(x, y))
				continue
			}
			if (x/8+y/8)%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{R: 231, G: 48, B: 74, A: 0xff})
			} else {
				img.SetRGBA(x, y, color.RGBA{R: 92, G: 18, B: 39, A: 0xff})
			}
		}
	}
	return img
}

func depthMapImage(p *RGBD) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.W, p.H))
	near := RGB{255, 218, 102}
	middle := RGB{51, 185, 143}
	far := RGB{41, 62, 111}
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			d := math.Max(1, p.DepthAt(x, y))
			t := clamp(math.Log10(d)/7, 0, 1)
			var c RGB
			if t < 0.5 {
				c = mixColor(near, middle, t*2)
			} else {
				c = mixColor(middle, far, (t-0.5)*2)
			}
			img.SetRGBA(x, y, c.ToColor())
		}
	}
	return img
}

func fillResultImage(fr *FillResult) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fr.W, fr.H))
	for y := 0; y < fr.H; y++ {
		for x := 0; x < fr.W; x++ {
			c := fr.Pixels[y*fr.W+x]
			img.SetRGBA(x, y, c.ToColor())
		}
	}
	return img
}

func fillSourceMap(fr *FillResult, raw image.Image) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fr.W, fr.H))
	for y := 0; y < fr.H; y++ {
		for x := 0; x < fr.W; x++ {
			i := y*fr.W + x
			if fr.Source[i] == fillOriginal {
				c := raw.At(x, y)
				r, g, b, _ := c.RGBA()
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(uint32(r) / 257 / 4),
					G: uint8(uint32(g) / 257 / 4),
					B: uint8(uint32(b) / 257 / 4),
					A: 0xff,
				})
				continue
			}
			c := RGB{255, 118, 48}
			if fr.Source[i] == fillHorizontal {
				c = RGB{54, 212, 239}
			} else if fr.Source[i] == fillVertical {
				c = RGB{247, 207, 80}
			} else if fr.Source[i] == fillFallback {
				c = RGB{232, 72, 155}
			}
			img.SetRGBA(x, y, c.ToColor())
		}
	}
	return img
}

func makeComparison(original *image.RGBA, raw *image.RGBA, overlay *image.RGBA,
	mask *image.Gray, filled *image.RGBA, holeStats HoleStats, yawDeg float64) *image.RGBA {
	const (
		margin  = 16
		gap     = 14
		panelW  = 760
		panelH  = 380
		headerH = 32
	)
	totalW := margin*2 + panelW*2 + gap
	totalH := margin*2 + (panelH+headerH)*2 + gap
	dst := image.NewRGBA(image.Rect(0, 0, totalW, totalH))
	fillImage(dst, RGB{15, 18, 22})

	place := func(src image.Image, col, row int, title string) {
		x := margin + col*(panelW+gap)
		y := margin + row*(panelH+headerH+gap)
		drawText(dst, x+2, y+6, title, 2, RGB{235, 231, 217})
		panel := resizeImage(src, panelW, panelH)
		drawImage(dst, panel, x, y+headerH)
	}

	place(original, 0, 0, "ORIGINAL RGBD PANORAMA")
	place(overlay, 1, 0, fmt.Sprintf("PAN %+.1f DEG / RAW COVERAGE", yawDeg))
	place(mask, 0, 1, fmt.Sprintf("HOLE MASK / %.2f%% MISSING", holeStats.Fraction*100))
	place(filled, 1, 1, "DEPTH-AWARE EDGE EXTENSION / FILLED")
	return dst
}

func fillImage(img *image.RGBA, c RGB) {
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			img.SetRGBA(x, y, c.ToColor())
		}
	}
}

func drawImage(dst *image.RGBA, src *image.RGBA, x0, y0 int) {
	for y := 0; y < src.Rect.Dy(); y++ {
		for x := 0; x < src.Rect.Dx(); x++ {
			px, py := x0+x, y0+y
			if px < 0 || px >= dst.Rect.Dx() || py < 0 || py >= dst.Rect.Dy() {
				continue
			}
			dst.SetRGBA(px, py, src.RGBAAt(x, y))
		}
	}
}
