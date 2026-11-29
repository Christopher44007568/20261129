package main

import (
	"halftone/font"
	"halftone/halftone"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

const (
	pixelsPerMM = 12.0
	zoomPPM     = 48.0
	screenLPI   = 40.0
	subSamples  = 4
	titleH      = 30
)

var (
	paper = halftone.Opaque(0.965, 0.945, 0.905)
	ink   = halftone.Opaque(0.055, 0.05, 0.065)
	frame = [4]uint8{150, 40, 35, 255}
	text  = [4]uint8{35, 30, 28, 255}
)

func newRenderer(ppm float64) *halftone.Renderer {
	return &halftone.Renderer{Paper: paper, PixelsPerMM: ppm, Samples: subSamples}
}

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// titledCanvas wraps an image with a paper-colored title bar.
func titledCanvas(body *image.NRGBA, title string) *image.NRGBA {
	w := body.Bounds().Dx()
	if need := font.TextWidth(title, 2) + 16; need > w {
		w = need
	}
	h := body.Bounds().Dy() + titleH
	canvas := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill(canvas, paperNRGBA())
	font.DrawString(canvas, 8, 8, 2, title, text)
	drawRect(canvas, 0, titleH-1, w, 1, [4]uint8{180, 170, 155, 255})
	paste(canvas, body, 0, titleH)
	return canvas
}

func paste(dst, src *image.NRGBA, x, y int) {
	b := src.Bounds()
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			dst.SetNRGBA(x+px, y+py, src.NRGBAAt(px, py))
		}
	}
}

func fill(img *image.NRGBA, c color.NRGBA) {
	b := img.Bounds()
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			img.SetNRGBA(px, py, c)
		}
	}
}

func paperNRGBA() color.NRGBA {
	c := paper
	return c.ToNRGBA()
}

func drawRect(img *image.NRGBA, x, y, w, h int, c [4]uint8) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			if x+dx >= 0 && y+dy >= 0 && x+dx < img.Bounds().Dx() && y+dy < img.Bounds().Dy() {
				img.SetNRGBA(x+dx, y+dy, color.NRGBA{R: c[0], G: c[1], B: c[2], A: c[3]})
			}
		}
	}
}

func mm(mm float64) int { return int(mm*pixelsPerMM + 0.5) }

func main() {
	out := "out"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	steps := []struct {
		name string
		fn   func(string) error
	}{
		{"ramp", renderRamp},
		{"magnifier", renderMagnifier},
		{"skirt", renderSkirt},
		{"frequency", renderFrequency},
	}
	for _, step := range steps {
		if err := step.fn(filepath.Join(out, step.name+".png")); err != nil {
			fatal(step.name, err)
		}
	}
}

func fatal(stage string, err error) {
	panic(stage + ": " + err.Error())
}
