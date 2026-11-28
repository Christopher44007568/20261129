package main

import "math"

// HDRImage is a linear-light RGB float panorama.
type HDRImage struct {
	W, H int
	Pix  []float64 // 3 * W * H, row-major
}

func NewHDRImage(w, h int) *HDRImage {
	return &HDRImage{W: w, H: h, Pix: make([]float64, 3*w*h)}
}

func (img *HDRImage) Set(x, y int, r, g, b float64) {
	i := 3 * (y*img.W + x)
	img.Pix[i] = r
	img.Pix[i+1] = g
	img.Pix[i+2] = b
}

// Sample bilinearly samples the equirectangular image at u,v in [0,1).
// u wraps horizontally, v clamps at the poles.
func (img *HDRImage) Sample(u, v float64) (r, g, b float64) {
	u = u - math.Floor(u)
	if v < 0 {
		v = 0
	}
	if v > 1-1e-9 {
		v = 1 - 1e-9
	}
	fx := u * float64(img.W)
	fy := v * float64(img.H)
	x0 := int(fx) % img.W
	y0 := int(fy)
	if y0 >= img.H-1 {
		y0 = img.H - 2
	}
	x1 := (x0 + 1) % img.W
	y1 := y0 + 1
	tx := fx - math.Floor(fx)
	ty := fy - math.Floor(fy)
	i00 := 3 * (y0*img.W + x0)
	i10 := 3 * (y0*img.W + x1)
	i01 := 3 * (y1*img.W + x0)
	i11 := 3 * (y1*img.W + x1)
	for c := 0; c < 3; c++ {
		top := img.Pix[i00+c]*(1-tx) + img.Pix[i10+c]*tx
		bot := img.Pix[i01+c]*(1-tx) + img.Pix[i11+c]*tx
		val := top*(1-ty) + bot*ty
		switch c {
		case 0:
			r = val
		case 1:
			g = val
		default:
			b = val
		}
	}
	return r, g, b
}

// hash returns a deterministic pseudo-random value in [0,1) for integers a,b.
func hash(a, b int) float64 {
	n := uint64(a)*0x9E3779B97F4A7C15 + uint64(b)*0xC2B2AE3D27D4EB4F + 0x165667B19E3779F9
	n ^= n >> 30
	n *= 0xBF58476D1CE4E5B9
	n ^= n >> 27
	n *= 0x94D049BB133111EB
	n ^= n >> 31
	return float64(n>>11) / float64(1<<53)
}
