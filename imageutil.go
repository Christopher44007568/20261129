package impostor

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func SaveShadedPNG(path string, img *ShadedImage) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img.NRGBA())
}

func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fillNRGBA(dst *image.NRGBA, c color.NRGBA) {
	for i := 0; i < len(dst.Pix); i += 4 {
		dst.Pix[i+0] = c.R
		dst.Pix[i+1] = c.G
		dst.Pix[i+2] = c.B
		dst.Pix[i+3] = c.A
	}
}

func blendNRGBA(dst *image.NRGBA, x, y int, c color.NRGBA) {
	a := float64(c.A) / 255
	b := dst.PixOffset(x, y)
	dst.Pix[b+0] = uint8(float64(c.R)*a + float64(dst.Pix[b+0])*(1-a))
	dst.Pix[b+1] = uint8(float64(c.G)*a + float64(dst.Pix[b+1])*(1-a))
	dst.Pix[b+2] = uint8(float64(c.B)*a + float64(dst.Pix[b+2])*(1-a))
	dst.Pix[b+3] = 255
}

func drawPanel(dst *image.NRGBA, panel *ShadedImage, ox, oy, w, h int) {
	for y := 0; y < h; y++ {
		sy := y * panel.Height / h
		for x := 0; x < w; x++ {
			sx := x * panel.Width / w
			si := sy*panel.Width + sx
			blendNRGBA(dst, ox+x, oy+y, color.NRGBA{
				R: panel.Pix[si*4+0],
				G: panel.Pix[si*4+1],
				B: panel.Pix[si*4+2],
				A: panel.Pix[si*4+3],
			})
		}
	}
}

func scaleShaded(src *ShadedImage, scale float64) *ShadedImage {
	w := int(math.Round(float64(src.Width) * scale))
	h := int(math.Round(float64(src.Height) * scale))
	out := &ShadedImage{
		Width:    w,
		Height:   h,
		Pix:      make([]uint8, w*h*4),
		Coverage: make([]float32, w*h),
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := x * src.Width / w
			sy := y * src.Height / h
			si := sy*src.Width + sx
			di := y*w + x
			copy(out.Pix[di*4:di*4+4], src.Pix[si*4:si*4+4])
			out.Coverage[di] = src.Coverage[si]
		}
	}
	return out
}

func diffHeat(score float64) color.NRGBA {
	score = clamp(score, 0, 1)
	if score < 0.34 {
		t := score / 0.34
		return color.NRGBA{uint8(10 + 18*t), uint8(18 + 44*t), uint8(32 + 112*t), 255}
	}
	if score < 0.72 {
		t := (score - 0.34) / 0.38
		return color.NRGBA{uint8(28 + 202*t), uint8(62 + 110*t), uint8(144 - 118*t), 255}
	}
	t := (score - 0.72) / 0.28
	return color.NRGBA{uint8(230 + 25*t), uint8(172 + 70*t), uint8(26 + 190*t), 255}
}
