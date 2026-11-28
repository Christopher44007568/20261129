package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// PlotSeries renders labeled polylines (triangle counts per frame) to a PNG.
func PlotSeries(path, title string, labels []string, series [][]float64,
	colors []color.RGBA, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	white := color.RGBA{255, 255, 255, 255}
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	_ = white

	maxV := 1.0
	for _, s := range series {
		for _, v := range s {
			if v > maxV {
				maxV = v
			}
		}
	}
	maxV *= 1.1

	const ml, mr, mt, mb = 70.0, 20.0, 40.0, 40.0
	pw, ph := float64(w)-ml-mr, float64(h)-mt-mb
	n := 0
	for _, s := range series {
		if len(s) > n {
			n = len(s)
		}
	}
	if n < 2 {
		return fmt.Errorf("need at least 2 samples")
	}
	toXY := func(i int, v float64) (float64, float64) {
		x := ml + pw*float64(i)/float64(n-1)
		y := mt + ph*(1-v/maxV)
		return x, y
	}

	// Grid + axes.
	grid := color.RGBA{220, 220, 220, 255}
	axis := color.RGBA{60, 60, 60, 255}
	for g := 0; g <= 4; g++ {
		y := mt + ph*float64(g)/4
		drawLine(img, ml, y, ml+pw, y, grid)
	}
	drawLine(img, ml, mt, ml, mt+ph, axis)
	drawLine(img, ml, mt+ph, ml+pw, mt+ph, axis)

	// Series lines.
	for si, s := range series {
		c := colors[si%len(colors)]
		for i := 0; i+1 < len(s); i++ {
			x0, y0 := toXY(i, s[i])
			x1, y1 := toXY(i+1, s[i+1])
			drawLine(img, x0, y0, x1, y1, c)
			drawLine(img, x0, y0+1, x1, y1+1, c)
		}
		for i := range s {
			x, y := toXY(i, s[i])
			fillRect(img, int(x)-3, int(y)-3, 7, 7, c)
		}
	}

	// Title + legend swatches (legend below the title to avoid overlap).
	drawLabel(img, int(ml), 6, title)
	lx := int(ml) + 10
	for i, lab := range labels {
		fillRect(img, lx+i*150, 20, 14, 14, colors[i%len(colors)])
		drawLabel(img, lx+i*150+20, 24, lab)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if xx >= 0 && yy >= 0 && xx < img.Bounds().Dx() && yy < img.Bounds().Dy() {
				img.SetRGBA(xx, yy, c)
			}
		}
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(x0 + (x1-x0)*t)
		y := int(y0 + (y1-y0)*t)
		if x >= 0 && y >= 0 && x < img.Bounds().Dx() && y < img.Bounds().Dy() {
			img.SetRGBA(x, y, c)
		}
	}
}

// 3x5 bitmap font for the few glyphs used in labels.
var glyphs = map[rune][5]uint8{
	'0': {0b111, 0b101, 0b101, 0b101, 0b111},
	'1': {0b010, 0b110, 0b010, 0b010, 0b111},
	'2': {0b111, 0b001, 0b111, 0b100, 0b111},
	'3': {0b111, 0b001, 0b111, 0b001, 0b111},
	'4': {0b101, 0b101, 0b111, 0b001, 0b001},
	'5': {0b111, 0b100, 0b111, 0b001, 0b111},
	'6': {0b111, 0b100, 0b111, 0b101, 0b111},
	'7': {0b111, 0b001, 0b001, 0b010, 0b010},
	'8': {0b111, 0b101, 0b111, 0b101, 0b111},
	'9': {0b111, 0b101, 0b111, 0b001, 0b111},
	'a': {0b010, 0b101, 0b111, 0b101, 0b101},
	'd': {0b110, 0b101, 0b101, 0b101, 0b110},
	'e': {0b111, 0b100, 0b110, 0b100, 0b111},
	'f': {0b011, 0b100, 0b110, 0b100, 0b100},
	'g': {0b111, 0b101, 0b111, 0b001, 0b111},
	'h': {0b101, 0b101, 0b111, 0b101, 0b101},
	'i': {0b111, 0b010, 0b010, 0b010, 0b111},
	'l': {0b100, 0b100, 0b100, 0b100, 0b111},
	'm': {0b101, 0b111, 0b111, 0b101, 0b101},
	'n': {0b110, 0b101, 0b101, 0b101, 0b101},
	'o': {0b111, 0b101, 0b101, 0b101, 0b111},
	'p': {0b111, 0b101, 0b111, 0b100, 0b100},
	'r': {0b111, 0b101, 0b110, 0b101, 0b101},
	's': {0b111, 0b100, 0b111, 0b001, 0b111},
	't': {0b111, 0b010, 0b010, 0b010, 0b010},
	'w': {0b101, 0b101, 0b111, 0b111, 0b101},
	' ': {0, 0, 0, 0, 0},
}

func drawLabel(img *image.RGBA, x, y int, s string) {
	ink := color.RGBA{40, 40, 40, 255}
	cx := x
	for _, ch := range s {
		g, ok := glyphs[ch]
		if !ok {
			cx += 5
			continue
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if g[row]&(1<<(2-col)) != 0 {
					img.SetRGBA(cx+col, y+row, ink)
				}
			}
		}
		cx += 4
	}
}
