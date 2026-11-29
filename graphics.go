package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func acesFilm(x float64) float64 {
	x = maxf(x, 0)
	return saturate((x * (2.51*x + 0.03)) / (x*(2.43*x+0.59) + 0.14))
}

func toneMap(c Vec3, exposure float64) Vec3 {
	return V3(
		acesFilm(c.X*exposure),
		acesFilm(c.Y*exposure),
		acesFilm(c.Z*exposure),
	)
}

func encodeSRGB(x float64) uint8 {
	x = saturate(x)
	if x <= 0.0031308 {
		x *= 12.92
	} else {
		x = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	return uint8(math.Round(saturate(x) * 255))
}

func colorFromLinear(c Vec3, exposure float64) color.RGBA {
	c = toneMap(c, exposure)
	return color.RGBA{
		R: encodeSRGB(c.X),
		G: encodeSRGB(c.Y),
		B: encodeSRGB(c.Z),
		A: 255,
	}
}

func writePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, im)
}

func sampleImageBilinear(im *EnvImage, u, v float64) Vec3 {
	u = saturate(u)
	v = saturate(v)
	return im.SampleUV(u, v)
}

func imageToRGBA(im *EnvImage, outW, outH int, exposure float64) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, outW, outH))
	for y := 0; y < outH; y++ {
		v := (float64(y) + 0.5) / float64(outH)
		for x := 0; x < outW; x++ {
			u := (float64(x) + 0.5) / float64(outW)
			c := sampleImageBilinear(im, u, v)
			out.SetRGBA(x, y, colorFromLinear(c, exposure))
		}
	}
	return out
}

func fillRect(dst *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > dst.Bounds().Dx() {
		x1 = dst.Bounds().Dx()
	}
	if y1 > dst.Bounds().Dy() {
		y1 = dst.Bounds().Dy()
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			dst.SetRGBA(x, y, c)
		}
	}
}

func blendRGBA(dst *image.RGBA, x, y int, c color.RGBA, alpha float64) {
	if !(image.Point{X: x, Y: y}).In(dst.Bounds()) {
		return
	}
	old := dst.RGBAAt(x, y)
	a := saturate(alpha)
	dst.SetRGBA(x, y, color.RGBA{
		R: uint8(float64(old.R)*(1-a) + float64(c.R)*a + 0.5),
		G: uint8(float64(old.G)*(1-a) + float64(c.G)*a + 0.5),
		B: uint8(float64(old.B)*(1-a) + float64(c.B)*a + 0.5),
		A: 255,
	})
}

func drawBilinear(dst *image.RGBA, src *EnvImage, x0, y0, w, h int, exposure float64) {
	for y := 0; y < h; y++ {
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			c := sampleImageBilinear(src, u, v)
			dst.SetRGBA(x0+x, y0+y, colorFromLinear(c, exposure))
		}
	}
}

func drawBorder(dst *image.RGBA, x0, y0, w, h int, c color.RGBA) {
	fillRect(dst, x0, y0, x0+w, y0+1, c)
	fillRect(dst, x0, y0+h-1, x0+w, y0+h, c)
	fillRect(dst, x0, y0, x0+1, y0+h, c)
	fillRect(dst, x0+w-1, y0, x0+w, y0+h, c)
}

func heatColor(t float64) color.RGBA {
	t = saturate(t)
	stops := []struct {
		t float64
		c Vec3
	}{
		{0.00, V3(0.015, 0.025, 0.10)},
		{0.22, V3(0.02, 0.22, 0.78)},
		{0.45, V3(0.00, 0.72, 0.82)},
		{0.62, V3(0.60, 0.96, 0.42)},
		{0.78, V3(1.00, 0.57, 0.05)},
		{1.00, V3(0.95, 0.06, 0.02)},
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			f := (t - stops[i-1].t) / (stops[i].t - stops[i-1].t)
			c := stops[i-1].c.Lerp(stops[i].c, f)
			return color.RGBA{
				R: uint8(saturate(c.X) * 255),
				G: uint8(saturate(c.Y) * 255),
				B: uint8(saturate(c.Z) * 255),
				A: 255,
			}
		}
	}
	return color.RGBA{R: 242, G: 15, B: 5, A: 255}
}

func saveEnvPNG(path string, im *EnvImage, exposure float64) error {
	return writePNG(path, imageToRGBA(im, im.W, im.H, exposure))
}
