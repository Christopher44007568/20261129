package main

import (
	"image"
	"image/color"
)

const (
	CanvasWidth  = 800
	CanvasHeight = 480
)

type rgb struct{ r, g, b uint8 }

var (
	colorInkBlack  = rgb{10, 10, 12}
	colorInkWhite  = rgb{245, 245, 245}
	colorInkYellow = rgb{255, 221, 0}
)

// lcg is a tiny deterministic PRNG so the generated image is reproducible.
type lcg struct{ state uint32 }

func (r *lcg) next() uint32 {
	r.state = r.state*1664525 + 1013904223
	return r.state
}

func (r *lcg) intn(n int) int { return int(r.next() % uint32(n)) }

// GenerateBackground paints a busy scene with checker, stripes, shapes and grain.
func GenerateBackground() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, CanvasWidth, CanvasHeight))
	rng := lcg{state: 0x51ED270B}

	lightTile := rgb{214, 205, 184}
	darkTile := rgb{74, 72, 66}

	// Base: checker board on the left, vertical stripes on the right.
	const tile = 48
	for y := 0; y < CanvasHeight; y++ {
		for x := 0; x < CanvasWidth; x++ {
			var c rgb
			if x < 400 {
				if ((x/tile)+(y/tile))%2 == 0 {
					c = lightTile
				} else {
					c = darkTile
				}
			} else {
				stripe := (x - 400) / 14
				if stripe%2 == 0 {
					c = rgb{96, 92, 82}
				} else {
					c = rgb{176, 168, 150}
				}
			}
			img.SetRGBA(x, y, rgba(c, 255))
		}
	}

	// Flat geometry intentionally crosses tile boundaries.
	fillRect(img, 505, 40, 770, 160, rgb{196, 58, 64})
	fillRect(img, 40, 300, 300, 430, rgb{38, 96, 196})
	fillCircle(img, 150, 140, 100, colorInkWhite)
	fillCircle(img, 400, 240, 80, rgb{140, 140, 142})
	fillCircle(img, 610, 330, 110, colorInkBlack)

	// Film grain creates local luminance flips that attack thin glyph strokes.
	for y := 0; y < CanvasHeight; y++ {
		for x := 0; x < CanvasWidth; x++ {
			delta := rng.intn(9) - 4
			i := img.PixOffset(x, y)
			img.Pix[i+0] = clamp8(int(img.Pix[i+0]) + delta)
			img.Pix[i+1] = clamp8(int(img.Pix[i+1]) + delta)
			img.Pix[i+2] = clamp8(int(img.Pix[i+2]) + delta)
			img.Pix[i+3] = 255
		}
	}
	return img
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c rgb) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, rgba(c, 255))
		}
	}
}

func fillCircle(img *image.RGBA, cx, cy, radius int, c rgb) {
	r2 := radius * radius
	for y := cy - radius; y <= cy+radius; y++ {
		if y < 0 || y >= CanvasHeight {
			continue
		}
		for x := cx - radius; x <= cx+radius; x++ {
			if x < 0 || x >= CanvasWidth {
				continue
			}
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				img.SetRGBA(x, y, rgba(c, 255))
			}
		}
	}
}

func rgba(c rgb, a uint8) color.RGBA {
	return color.RGBA{R: c.r, G: c.g, B: c.b, A: a}
}

func clamp8(v int) uint8 {
	switch {
	case v < 0:
		return 0
	case v > 255:
		return 255
	default:
		return uint8(v)
	}
}
