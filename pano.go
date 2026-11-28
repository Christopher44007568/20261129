package main

import "math"

// FImage is a float64 RGB image used as the filtering-precision backing
// store for panoramas and cube faces.
type FImage struct {
	W, H int
	Pix  []float64 // 3 channels, row-major
}

func NewFImage(w, h int) *FImage {
	return &FImage{W: w, H: h, Pix: make([]float64, w*h*3)}
}

func (im *FImage) Set(x, y int, r, g, b float64) {
	i := (y*im.W + x) * 3
	im.Pix[i], im.Pix[i+1], im.Pix[i+2] = r, g, b
}

func (im *FImage) At(x, y int) (r, g, b float64) {
	i := (y*im.W + x) * 3
	return im.Pix[i], im.Pix[i+1], im.Pix[i+2]
}

// dirToEquirect maps a unit direction to equirectangular (u,v) in [0,1].
// Longitude wraps around; latitude is derived from asin so the poles are
// single points (v=0 at zenith, v=1 at nadir).
func dirToEquirect(d Vec3) (u, v float64) {
	d = d.Norm()
	lon := math.Atan2(d.Z, d.X)         // -pi..pi
	lat := math.Asin(clamp(d.Y, -1, 1)) // -pi/2..pi/2
	u = (lon + math.Pi) / (2 * math.Pi)
	v = 0.5 - lat/math.Pi
	return u, v
}

// equirectToDir is the inverse of dirToEquirect.
func equirectToDir(u, v float64) Vec3 {
	lon := u*2*math.Pi - math.Pi
	lat := math.Pi/2 - v*math.Pi
	c := math.Cos(lat)
	return Vec3{c * math.Cos(lon), math.Sin(lat), c * math.Sin(lon)}
}

// SampleEquirect bilinearly samples the panorama at (u,v) in [0,1].
// u wraps horizontally (longitude is periodic). v is clamped, never
// wrapped: at the poles all longitudes converge to one point, and
// wrapping v would mirror into the opposite hemisphere (极区卷错).
func (im *FImage) SampleEquirect(u, v float64) (r, g, b float64) {
	x := u*float64(im.W) - 0.5
	y := v*float64(im.H) - 0.5
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := x - float64(x0)
	fy := y - float64(y0)
	wrap := func(i int) int { return ((i % im.W) + im.W) % im.W }
	clampY := func(j int) int {
		if j < 0 {
			return 0
		}
		if j > im.H-1 {
			return im.H - 1
		}
		return j
	}
	c00r, c00g, c00b := im.At(wrap(x0), clampY(y0))
	c10r, c10g, c10b := im.At(wrap(x0+1), clampY(y0))
	c01r, c01g, c01b := im.At(wrap(x0), clampY(y0+1))
	c11r, c11g, c11b := im.At(wrap(x0+1), clampY(y0+1))
	lerp := func(a, b, f float64) float64 { return a + (b-a)*f }
	r = lerp(lerp(c00r, c10r, fx), lerp(c01r, c11r, fx), fy)
	g = lerp(lerp(c00g, c10g, fx), lerp(c01g, c11g, fx), fy)
	b = lerp(lerp(c00b, c10b, fx), lerp(c01b, c11b, fx), fy)
	return r, g, b
}
