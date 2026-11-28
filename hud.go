package main

import (
	"image"
	"image/color"
	"math"
)

var glyphs = map[rune][7]uint8{
	' ': {0, 0, 0, 0, 0, 0, 0},
	'0': {0b01110, 0b10001, 0b10011, 0b10101, 0b11001, 0b10001, 0b01110},
	'1': {0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'2': {0b01110, 0b10001, 0b00001, 0b00010, 0b00100, 0b01000, 0b11111},
	'3': {0b11110, 0b00001, 0b00001, 0b01110, 0b00001, 0b00001, 0b11110},
	'4': {0b00010, 0b00110, 0b01010, 0b10010, 0b11111, 0b00010, 0b00010},
	'F': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'L': {0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b11111},
	'O': {0b01110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
}

func drawText(img *image.RGBA, x, y int, text string, scale int, c color.RGBA) {
	cursor := x
	for _, r := range text {
		g, ok := glyphs[r]
		if !ok {
			cursor += 6 * scale
			continue
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if g[row]&(1<<uint(4-col)) == 0 {
					continue
				}
				fillRect(img, cursor+col*scale, y+row*scale, scale, scale, c)
			}
		}
		cursor += 6 * scale
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	b := img.Bounds()
	for yy := y; yy < y+h; yy++ {
		if yy < b.Min.Y || yy >= b.Max.Y {
			continue
		}
		for xx := x; xx < x+w; xx++ {
			if xx < b.Min.X || xx >= b.Max.X {
				continue
			}
			off := img.PixOffset(xx, yy)
			img.Pix[off], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3] = c.R, c.G, c.B, 255
		}
	}
}

func drawLightMarker(img *image.RGBA, cx, cy int, light Light, c color.RGBA) {
	dirX := math.Cos(light.Azimuth)
	dirY := math.Sin(light.Azimuth)
	shadow := color.RGBA{2, 13, 15, 255}
	drawDisc(img, cx, cy, 7, shadow)
	drawDisc(img, cx, cy, 5, c)
	x0 := float64(cx) + dirX*6
	y0 := float64(cy) + dirY*6
	x1 := float64(cx) + dirX*17
	y1 := float64(cy) + dirY*17
	drawLine(img, int(x0), int(y0), int(x1), int(y1), c)
	px, py := -dirY, dirX
	drawLine(img, int(x1), int(y1), int(x1-dirX*5+px*3.5), int(y1-dirY*5+py*3.5), c)
	drawLine(img, int(x1), int(y1), int(x1-dirX*5-px*3.5), int(y1-dirY*5-py*3.5), c)
}

func drawDisc(img *image.RGBA, cx, cy, radius int, c color.RGBA) {
	r2 := radius * radius
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				fillRect(img, x, y, 1, 1, c)
			}
		}
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		fillRect(img, x0, y0, 1, 1, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
