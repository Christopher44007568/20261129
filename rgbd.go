package main

import (
	"image"
	"image/color"
	"math"
)

// RGB is a linear-ish sRGB color used by the procedural renderer.
type RGB struct {
	R, G, B uint8
}

func (c RGB) RGBA() (uint32, uint32, uint32, uint32) {
	return uint32(c.R) * 0x101, uint32(c.G) * 0x101, uint32(c.B) * 0x101, 0xffff
}

func (c RGB) ToColor() color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff}
}

// RGBD is a cylindrical panorama with one depth value per pixel.
// Pixels are sampled at their centers. HorizonY is the image row with
// zero latitude, which keeps the horizon exactly horizontal.
type RGBD struct {
	W, H     int
	HFOV     float64
	HorizonY float64
	Pixels   []RGB
	Depth    []float64
}

func NewRGBD(w, h int, hfov, horizonY float64) *RGBD {
	return &RGBD{
		W:        w,
		H:        h,
		HFOV:     hfov,
		HorizonY: horizonY,
		Pixels:   make([]RGB, w*h),
		Depth:    make([]float64, w*h),
	}
}

func (p *RGBD) index(x, y int) int {
	return y*p.W + x
}

func (p *RGBD) Set(x, y int, c RGB, depth float64) {
	if x < 0 || x >= p.W || y < 0 || y >= p.H {
		return
	}
	i := p.index(x, y)
	p.Pixels[i] = c
	if depth > 0 {
		p.Depth[i] = depth
	}
}

func (p *RGBD) ColorAt(x, y int) RGB {
	return p.Pixels[p.index(x, y)]
}

func (p *RGBD) DepthAt(x, y int) float64 {
	return p.Depth[p.index(x, y)]
}

// pixelsPerRadian is identical horizontally and vertically.
func (p *RGBD) pixelsPerRadian() float64 {
	return float64(p.W) / p.HFOV
}

// LonLatAt returns the direction of a pixel center.
func (p *RGBD) LonLatAt(x, y int) (lon, lat float64) {
	lon = ((float64(x)+0.5)/float64(p.W) - 0.5) * p.HFOV
	lat = (p.HorizonY - (float64(y) + 0.5)) / p.pixelsPerRadian()
	return lon, lat
}

// PixelAtLonLat returns the continuous pixel-center coordinate for a direction.
func (p *RGBD) PixelAtLonLat(lon, lat float64) (x, y float64) {
	ppr := p.pixelsPerRadian()
	x = (lon/p.HFOV+0.5)*float64(p.W) - 0.5
	y = p.HorizonY - lat*ppr - 0.5
	return x, y
}

func (p *RGBD) ToImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.W, p.H))
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			c := p.ColorAt(x, y)
			img.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff})
		}
	}
	return img
}

type Vec3 struct {
	X, Y, Z float64
}

func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z}
}

func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z}
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
}

func direction(lon, lat float64) Vec3 {
	cl := math.Cos(lat)
	return Vec3{X: cl * math.Sin(lon), Y: math.Sin(lat), Z: cl * math.Cos(lon)}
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

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

func mixColor(a, b RGB, t float64) RGB {
	t = clamp(t, 0, 1)
	return RGB{
		R: uint8(clamp(lerp(float64(a.R), float64(b.R), t), 0, 255)),
		G: uint8(clamp(lerp(float64(a.G), float64(b.G), t), 0, 255)),
		B: uint8(clamp(lerp(float64(a.B), float64(b.B), t), 0, 255)),
	}
}
