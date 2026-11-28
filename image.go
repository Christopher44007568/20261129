package main

import (
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
)

// Image 是线性光空间的 RGB 浮点图像，像素按 RGBRGB... 交错存储。
type Image struct {
	W, H int
	Pix  []float32
}

func newImage(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]float32, w*h*3)}
}

func (im *Image) idx(x, y int) int {
	return (y*im.W + x) * 3
}

func (im *Image) at(x, y int) (r, g, b float32) {
	i := im.idx(x, y)
	return im.Pix[i], im.Pix[i+1], im.Pix[i+2]
}

func (im *Image) set(x, y int, r, g, b float32) {
	i := im.idx(x, y)
	im.Pix[i], im.Pix[i+1], im.Pix[i+2] = r, g, b
}

// Load 解码任意 stdlib 支持的位图（PNG/JPEG），并转到线性空间。
func Load(path string) (*Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	im := newImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cr, cg, cb, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			im.set(x, y,
				srgbToLinear(float32(cr)/65535.0),
				srgbToLinear(float32(cg)/65535.0),
				srgbToLinear(float32(cb)/65535.0),
			)
		}
	}
	return im, nil
}

// SavePNG 把线性图像编码回 sRGB 8 位 PNG。
func (im *Image) SavePNG(path string) error {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			r, g, b := im.at(x, y)
			i := out.PixOffset(x, y)
			out.Pix[i+0] = uint8(linearToSRGB(r) * 255.0)
			out.Pix[i+1] = uint8(linearToSRGB(g) * 255.0)
			out.Pix[i+2] = uint8(linearToSRGB(b) * 255.0)
			out.Pix[i+3] = 255
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

// Luminance 在线性空间计算灰度图。
func (im *Image) Luminance() []float32 {
	lum := make([]float32, im.W*im.H)
	for p := 0; p < im.W*im.H; p++ {
		i := p * 3
		lum[p] = luminance(im.Pix[i], im.Pix[i+1], im.Pix[i+2])
	}
	return lum
}
