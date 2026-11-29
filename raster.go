package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// FImage is a premultiplied-alpha RGBA float image (0..1 per channel).
type FImage struct {
	W, H int
	P    []float64
}

func NewFImage(w, h int) *FImage {
	return &FImage{W: w, H: h, P: make([]float64, w*h*4)}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep(e0, e1, x float64) float64 {
	t := clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

// Over composites a premultiplied source pixel over the destination.
func (im *FImage) Over(x, y int, r, g, b, a float64) {
	if x < 0 || y < 0 || x >= im.W || y >= im.H || a <= 0 {
		return
	}
	i := (y*im.W + x) * 4
	ia := 1 - a
	im.P[i+0] = r + im.P[i+0]*ia
	im.P[i+1] = g + im.P[i+1]*ia
	im.P[i+2] = b + im.P[i+2]*ia
	im.P[i+3] = a + im.P[i+3]*ia
}

// BlendStraight converts straight color+alpha to premultiplied and composites.
func (im *FImage) BlendStraight(x, y int, r, g, b, a float64) {
	im.Over(x, y, r*a, g*a, b*a, a)
}

func (im *FImage) At(x, y int) (float64, float64, float64, float64) {
	i := (y*im.W + x) * 4
	return im.P[i], im.P[i+1], im.P[i+2], im.P[i+3]
}

// Sample bilinearly at fractional coordinates (clamped at borders).
func (im *FImage) Sample(x, y float64) (float64, float64, float64, float64) {
	x = clamp(x, 0, float64(im.W-1))
	y = clamp(y, 0, float64(im.H-1))
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= im.W {
		x1 = im.W - 1
	}
	if y1 >= im.H {
		y1 = im.H - 1
	}
	fx := x - float64(x0)
	fy := y - float64(y0)
	w00 := (1 - fx) * (1 - fy)
	w10 := fx * (1 - fy)
	w01 := (1 - fx) * fy
	w11 := fx * fy
	i00 := (y0*im.W + x0) * 4
	i10 := (y0*im.W + x1) * 4
	i01 := (y1*im.W + x0) * 4
	i11 := (y1*im.W + x1) * 4
	var r, g, b, a float64
	for c := 0; c < 4; c++ {
		v := w00*im.P[i00+c] + w10*im.P[i10+c] + w01*im.P[i01+c] + w11*im.P[i11+c]
		switch c {
		case 0:
			r = v
		case 1:
			g = v
		case 2:
			b = v
		case 3:
			a = v
		}
	}
	return r, g, b, a
}

// Downscale resamples to a smaller image with a box average.
func (im *FImage) Downscale(w, h int) *FImage {
	out := NewFImage(w, h)
	sx := float64(im.W) / float64(w)
	sy := float64(im.H) / float64(h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := im.Sample((float64(x)+0.5)*sx-0.5, (float64(y)+0.5)*sy-0.5)
			i := (y*w + x) * 4
			out.P[i], out.P[i+1], out.P[i+2], out.P[i+3] = r, g, b, a
		}
	}
	return out
}

// SavePNG unpremultiplies, clamps and writes an 8-bit PNG.
func (im *FImage) SavePNG(path string) error {
	img := image.NewNRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			i := (y*im.W + x) * 4
			a := clamp01(im.P[i+3])
			var r, g, b float64
			if a > 1e-9 {
				r = clamp01(im.P[i+0] / a)
				g = clamp01(im.P[i+1] / a)
				b = clamp01(im.P[i+2] / a)
			}
			o := (y*im.W + x) * 4
			img.Pix[o+0] = uint8(math.Round(r * 255))
			img.Pix[o+1] = uint8(math.Round(g * 255))
			img.Pix[o+2] = uint8(math.Round(b * 255))
			img.Pix[o+3] = uint8(math.Round(a * 255))
		}
	}
	_ = color.NRGBA{}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	return enc.Encode(f, img)
}

// circleCov returns anti-aliased coverage of a circle at pixel center.
func circleCov(dx, dy, r float64) float64 {
	d := math.Sqrt(dx*dx + dy*dy)
	return clamp01(r + 0.5 - d)
}

// roundedRectCov returns anti-aliased coverage of an axis-aligned rounded rect.
func roundedRectCov(px, py, x0, y0, x1, y1, rad float64) float64 {
	qx := math.Abs(px-(x0+x1)/2) - (x1-x0)/2 + rad
	qy := math.Abs(py-(y0+y1)/2) - (y1-y0)/2 + rad
	ax := math.Max(qx, 0)
	ay := math.Max(qy, 0)
	d := math.Sqrt(ax*ax+ay*ay) + math.Min(math.Max(qx, qy), 0) - rad
	return clamp01(0.5 - d)
}
