package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"gamutmap/internal/colorfx"
	"gamutmap/internal/render"
	"gamutmap/internal/scene"
)

func main() {
	outDir := "out"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("create output dir: %v", err)
	}

	sc := scene.Build()

	wide := render.NewRenderer(colorfx.WideGamut())
	std := render.NewRenderer(colorfx.SRGB())

	wideImg := wide.Render(sc)
	stdImg := std.Render(sc)

	must(writePNG(filepath.Join(outDir, "monitor_wide_rec2020.png"), wideImg))
	must(writePNG(filepath.Join(outDir, "monitor_srgb.png"), stdImg))
	must(writePNG(filepath.Join(outDir, "comparison.png"), sideBySide(wideImg, stdImg)))

	log.Printf("wrote monitor_wide_rec2020.png, monitor_srgb.png, comparison.png to %s", outDir)
}

func sideBySide(a, b *image.RGBA) *image.RGBA {
	gap := 24
	w := a.Bounds().Dx() + b.Bounds().Dx() + gap
	h := max(a.Bounds().Dy(), b.Bounds().Dy())
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.SetRGBA(x, y, color.RGBA{R: 210, G: 214, B: 220, A: 255})
		}
	}
	drawAt(out, a, 0, 0)
	drawAt(out, b, a.Bounds().Dx()+gap, 0)
	return out
}

func drawAt(dst *image.RGBA, src *image.RGBA, ox, oy int) {
	sb := src.Bounds()
	for y := sb.Min.Y; y < sb.Max.Y; y++ {
		for x := sb.Min.X; x < sb.Max.X; x++ {
			dst.SetRGBA(ox+x, oy+y, src.RGBAAt(x, y))
		}
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
