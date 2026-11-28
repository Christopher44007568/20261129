package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

const (
	panelW = 760
	panelH = 920
	ss     = 2
)

func (c *Canvas) toImage(factor int) *image.RGBA {
	w, h := c.W/factor, c.H/factor
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a float64
			for dy := 0; dy < factor; dy++ {
				for dx := 0; dx < factor; dx++ {
					i := ((y*factor+dy)*c.W + x*factor + dx) * 4
					r += c.Pix[i]
					g += c.Pix[i+1]
					b += c.Pix[i+2]
					a += c.Pix[i+3]
				}
			}
			n := float64(factor * factor)
			o := img.PixOffset(x, y)
			img.Pix[o+0] = uint8(clamp255(r / n * 255))
			img.Pix[o+1] = uint8(clamp255(g / n * 255))
			img.Pix[o+2] = uint8(clamp255(b / n * 255))
			img.Pix[o+3] = uint8(clamp255(a/n*255 + 0.5))
		}
	}
	return img
}

func clamp255(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v + 0.5
}

func savePNG(img *image.RGBA, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func paste(dst, src *image.RGBA, x0, y0 int) {
	for y := 0; y < src.Bounds().Dy(); y++ {
		copy(dst.Pix[dst.PixOffset(x0, y0+y):dst.PixOffset(x0, y0+y)+src.Bounds().Dx()*4],
			src.Pix[src.PixOffset(0, y):src.PixOffset(0, y)+src.Bounds().Dx()*4])
	}
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	parts := assembly()
	zero := make([]float64, len(parts))
	full := make([]float64, len(parts))
	partial := make([]float64, len(parts))
	for i := range full {
		full[i] = 1
	}
	for i, p := range parts {
		switch p.Tag {
		case "P3":
			partial[i] = 0.4
		case "P4":
			partial[i] = 0.55
		case "P6":
			partial[i] = 0.75
		case "P7":
			partial[i] = 0.6
		}
		if p.Name == "BOLT" {
			partial[i] = 0.6
		}
	}
	type panel struct {
		file  string
		title string
		t     []float64
	}
	panels := []panel{
		{"assembly.png", "ASSEMBLY", zero},
		{"full_exploded.png", "EXPLODED VIEW", full},
		{"partial_exploded.png", "PARTIAL EXPLODE", partial},
	}
	var imgs []*image.RGBA
	for i, pn := range panels {
		c := renderScene(parts, pn.t, panelW*ss, panelH*ss, ss)
		drawFrame(c, pn.title, fmt.Sprintf("S%d/4", i+1), ss)
		img := c.toImage(ss)
		imgs = append(imgs, img)
		if err := savePNG(img, filepath.Join(outDir, pn.file)); err != nil {
			panic(err)
		}
		fmt.Println("wrote", pn.file)
	}
	leg := renderLegend(parts, panelW*ss, panelH*ss, ss)
	drawFrame(leg, "LEGEND", "S4/4", ss)
	legImg := leg.toImage(ss)
	imgs = append(imgs, legImg)
	if err := savePNG(legImg, filepath.Join(outDir, "legend.png")); err != nil {
		panic(err)
	}
	fmt.Println("wrote legend.png")
	gap := 24
	sheet := image.NewRGBA(image.Rect(0, 0, 4*panelW+5*gap, panelH+2*gap))
	for i := range sheet.Pix {
		sheet.Pix[i] = 0
	}
	bg := colPaper.Scale(0.55)
	for i := 0; i < len(sheet.Pix); i += 4 {
		sheet.Pix[i+0] = uint8(clamp255(bg.R * 255))
		sheet.Pix[i+1] = uint8(clamp255(bg.G * 255))
		sheet.Pix[i+2] = uint8(clamp255(bg.B * 255))
		sheet.Pix[i+3] = 255
	}
	for i, img := range imgs {
		paste(sheet, img, gap+i*(panelW+gap), gap)
	}
	if err := savePNG(sheet, filepath.Join(outDir, "blueprint_sheet.png")); err != nil {
		panic(err)
	}
	fmt.Println("wrote blueprint_sheet.png")
}
