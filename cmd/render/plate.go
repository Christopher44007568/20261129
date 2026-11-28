package main

import (
	"image"
	"image/color"
	"math"
)

const (
	plateMaxAlpha = 0.55
	platePadding  = 18
	plateRadius   = 16
	plateFeather  = 2
)

// RoundedRectMask builds a soft alpha mask for a rounded rectangle.
func RoundedRectMask(bounds image.Rectangle, radius, feather int) *Mask {
	w := bounds.Dx()
	h := bounds.Dy()
	mask := &Mask{Alpha: make([]uint8, w*h), W: w, H: h}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dist := roundedRectDistance(x, y, w, h, radius)
			var alpha uint8 = 255
			if dist >= float64(feather)/2 {
				alpha = 0
			} else if dist > -float64(feather)/2 {
				t := (dist + float64(feather)/2) / float64(feather)
				alpha = uint8(255 * t)
			}
			mask.Alpha[y*w+x] = alpha
		}
	}
	return mask
}

// roundedRectDistance returns the signed distance to a rounded rectangle edge.
// Negative is inside, positive outside; zero lands on the boundary.
func roundedRectDistance(x, y, w, h, radius int) float64 {
	r := float64(radius)
	fx := float64(x) + 0.5
	fy := float64(y) + 0.5
	qx := math.Abs(fx-float64(w)/2) - (float64(w)/2 - r)
	qy := math.Abs(fy-float64(h)/2) - (float64(h)/2 - r)
	outside := sqrt(math.Max(qx, 0)*math.Max(qx, 0) + math.Max(qy, 0)*math.Max(qy, 0))
	return outside + math.Min(math.Max(qx, qy), 0) - r
}

func sqrt(v float64) float64 { return math.Sqrt(v) }

// plateAlpha searches for the smallest alpha that reaches the contrast target
// for the worst-case pixel inside the plate region, then caps it so the
// underlying image stays visible through the backing.
func plateAlpha(img *image.RGBA, rect image.Rectangle, plate, text rgb) float64 {
	// Bisection on alpha against the actual worst pixel contrast.
	lo, hi := 0.0, plateMaxAlpha
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		if plateSatisfies(img, rect, plate, text, mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}

func plateSatisfies(img *image.RGBA, rect image.Rectangle, plate, text rgb, alpha float64) bool {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			bg := pixelRGB(img, x, y)
			covered := blend(bg, plate, alpha)
			ratio := ContrastRatio(opaque(covered), opaque(text))
			if ratio < ContrastTarget {
				return false
			}
		}
	}
	return true
}

func blend(bg, ink rgb, alpha float64) rgb {
	return rgb{
		r: clamp8(int(float64(bg.r)*(1-alpha) + float64(ink.r)*alpha)),
		g: clamp8(int(float64(bg.g)*(1-alpha) + float64(ink.g)*alpha)),
		b: clamp8(int(float64(bg.b)*(1-alpha) + float64(ink.b)*alpha)),
	}
}

func pixelRGB(img *image.RGBA, x, y int) rgb {
	i := img.PixOffset(x, y)
	return rgb{r: img.Pix[i], g: img.Pix[i+1], b: img.Pix[i+2]}
}

func opaque(c rgb) color.RGBA {
	return color.RGBA{R: c.r, G: c.g, B: c.b, A: 255}
}
