package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// ss is the supersampling factor used for cheap anti-aliasing.
const ss = 3

// Render draws the scene with the given encodings and returns the final image.
func Render(objs []Object, enc Encodings, w, h int) *image.RGBA {
	big := image.NewRGBA(image.Rect(0, 0, w*ss, h*ss))
	fillBackground(big, enc)

	// Painter's algorithm: farthest first so nearer objects overlap correctly.
	sorted := append([]Object(nil), objs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Z > sorted[j].Z })

	baseR := float64(min(w, h)) * 0.085 * ss
	for _, o := range sorted {
		cx := o.X * float64(big.Bounds().Dx())
		cy := o.Y * float64(big.Bounds().Dy())
		r := baseR * depthRadius(o.Z, enc)
		ol := depthOutline(o.Z, enc) * ss
		drawDisc(big, cx, cy, r+ol, outlineColor(o.Z, enc))
		drawDisc(big, cx, cy, r, fillColor(o.Z, enc))
	}
	return downsample(big, w, h)
}

// depthRadius maps depth to a radius factor: near = 1.0, far = 0.55.
func depthRadius(z float64, enc Encodings) float64 {
	if !enc.Size {
		return 1
	}
	return 1.0 - 0.45*z
}

// depthOutline maps depth to outline thickness in pixels: near = 8, far = 1.
func depthOutline(z float64, enc Encodings) float64 {
	if !enc.Outline {
		return 0
	}
	return 1.0 + (1.0-z)*7.0
}

// fillColor combines the hue and luminance encodings. With both off it
// returns a neutral mid-gray so shapes stay visible without any color cue.
func fillColor(z float64, enc Encodings) color.RGBA {
	hue := 0.6 // neutral: fixed blue-gray hue, saturation 0 when hue is off
	sat := 0.0
	val := 0.62
	if enc.Hue {
		hue = z * 240.0 // near = warm red (0 deg), far = cool blue (240 deg)
		sat = 0.55
	}
	if enc.Luminance {
		val = 0.92 - 0.62*z // near = bright, far = dark
	}
	return hsvToRGB(hue, sat, val)
}

// outlineColor is a dark neutral ring; slightly darker for far objects so
// thin far outlines do not visually shout against the background.
func outlineColor(z float64, enc Encodings) color.RGBA {
	v := 0.16 + 0.30*z
	if enc.Luminance {
		v = 0.12 + 0.20*z
	}
	g := uint8(clamp01(v) * 255)
	return color.RGBA{R: g, G: g, B: g, A: 255}
}

// fillBackground paints a soft vertical gradient. In no-color mode it stays
// grayscale so no hue leaks into the "color off" comparison.
func fillBackground(img *image.RGBA, enc Encodings) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		t := float64(y-b.Min.Y) / float64(b.Dy()-1)
		var c color.RGBA
		if enc.Hue {
			c = hsvToRGB(220, 0.10, 0.96-0.10*t)
		} else {
			g := uint8((0.96 - 0.10*t) * 255)
			c = color.RGBA{R: g, G: g, B: g, A: 255}
		}
		for x := b.Min.X; x < b.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

// drawDisc fills a circle of radius r centered at (cx, cy).
func drawDisc(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	if r <= 0 {
		return
	}
	b := img.Bounds()
	x0 := max(b.Min.X, int(math.Floor(cx-r)))
	x1 := min(b.Max.X, int(math.Ceil(cx+r)))
	y0 := max(b.Min.Y, int(math.Floor(cy-r)))
	y1 := min(b.Max.Y, int(math.Ceil(cy+r)))
	r2 := r * r
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			if dx*dx+dy*dy <= r2 {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

// downsample averages ss*ss blocks of the supersampled image.
func downsample(src *image.RGBA, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var rs, gs, bs uint32
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					o := src.PixOffset(x*ss+i, y*ss+j)
					rs += uint32(src.Pix[o+0])
					gs += uint32(src.Pix[o+1])
					bs += uint32(src.Pix[o+2])
				}
			}
			n := uint32(ss * ss)
			d := dst.PixOffset(x, y)
			dst.Pix[d+0] = uint8(rs / n)
			dst.Pix[d+1] = uint8(gs / n)
			dst.Pix[d+2] = uint8(bs / n)
			dst.Pix[d+3] = 255
		}
	}
	return dst
}

// hsvToRGB converts H (degrees, [0,360)), S and V ([0,1]) to RGBA.
func hsvToRGB(h, s, v float64) color.RGBA {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{
		R: uint8(clamp01(r+m) * 255),
		G: uint8(clamp01(g+m) * 255),
		B: uint8(clamp01(b+m) * 255),
		A: 255,
	}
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
