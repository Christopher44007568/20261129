// Package font provides a tiny built-in 5x7 bitmap font so the demo images
// can carry labels without any third-party dependency.
package font

import (
	"image"
	"image/color"
	"strings"
)

const (
	glyphWidth  = 5
	glyphHeight = 7
)

// glyphs stores one glyph per 7-row pattern; '#' marks a lit pixel.
var glyphs = map[rune][]string{}

// DrawString renders text with the top-left at (x,y) and a square scale.
func DrawString(img *image.NRGBA, x, y, scale int, text string, foreground [4]uint8) {
	text = strings.ToUpper(text)
	cx := x
	for _, r := range text {
		pattern, ok := glyphs[r]
		if !ok {
			pattern = glyphs[' ']
		}
		for row := 0; row < glyphHeight; row++ {
			for col := 0; col < glyphWidth; col++ {
				if pattern[row][col] != '#' {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.SetNRGBA(cx+col*scale+dx, y+row*scale+dy,
							color.NRGBA{R: foreground[0], G: foreground[1], B: foreground[2], A: foreground[3]})
					}
				}
			}
		}
		cx += (glyphWidth + 1) * scale
	}
}

// TextWidth returns the rendered width including inter-glyph spacing.
func TextWidth(text string, scale int) int {
	return len([]rune(text)) * (glyphWidth + 1) * scale
}
