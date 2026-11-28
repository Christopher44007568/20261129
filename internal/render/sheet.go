package render

import (
	"fmt"
	"image"

	"routepalette/internal/colorlab"
	"routepalette/internal/palette"
)

const (
	sheetW    = 2000
	sheetH    = 1440
	margin    = 48.0
	gridGap   = 24.0
	cardH     = 552.0
	headerEnd = 124.0
	gridTop   = 148.0
	footerY   = 1296.0
)

func Sheet(p palette.Palette) (*image.RGBA, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	c := NewCanvas(sheetW, sheetH, p.Background)
	drawHeader(c, p)

	cardW := (sheetW - 2*margin - 2*gridGap) / 3
	x1 := margin
	x2 := x1 + cardW + gridGap
	x3 := x2 + cardW + gridGap
	y2 := gridTop + cardH + gridGap

	drawPanel(c, Rect{x1, gridTop, cardW, cardH}, "NORMAL VISION", "REFERENCE", p, colorlab.Normal)
	drawPanel(c, Rect{x2, gridTop, cardW, cardH}, "PROTANOPIA", "SIMULATED", p, colorlab.Protanopia)
	drawPanel(c, Rect{x3, gridTop, cardW, cardH}, "DEUTERANOPIA", "SIMULATED", p, colorlab.Deuteranopia)
	drawPanel(c, Rect{x1, y2, cardW, cardH}, "TRITANOPIA", "SIMULATED", p, colorlab.Tritanopia)
	drawPanel(c, Rect{x2, y2, cardW, cardH}, "GRAYSCALE", "HUE REMOVED", p, colorlab.Grayscale)
	drawAuditPanel(c, Rect{x3, y2, cardW, cardH}, p)

	drawFooter(c, p)
	return c.Image(), nil
}

func drawHeader(c *Canvas, p palette.Palette) {
	barH := 78.0 / 4
	for i, cat := range p.Categories {
		c.FillRect(margin, 32+float64(i)*barH, 7, barH+0.2, cat.Color)
	}
	c.Text(margin+23, 27, "COLOR-SAFE ROUTE SYSTEM", 5, p.Ink)
	c.Text(margin+24, 74, "NORMAL VISION / THREE CVD MODES / GRAYSCALE", 2, p.Muted)
	c.Text(margin+24, 94, "LUMINANCE LOCK + WIDTH + SYMBOL + LINE PATTERN", 2, p.Muted)

	badge := Rect{X: sheetW - margin - 332, Y: 28, W: 332, H: 82}
	c.FillRoundRect(badge.X, badge.Y, badge.W, badge.H, 13, p.Ink, 1)
	c.Text(badge.X+18, badge.Y+12, "PALETTE SPACE", 2, colorlab.RGB{R: .63, G: .68, B: .66})
	c.Text(badge.X+18, badge.Y+35, p.Space.Label(), 4, colorlab.RGB{R: .96, G: .94, B: .89})
	c.TextRight(badge.X+badge.W-18, badge.Y+13, "SWITCHABLE", 2, colorlab.RGB{R: .63, G: .68, B: .66})
	c.TextRight(badge.X+badge.W-18, badge.Y+54, "LUMA LOCK", 2, colorlab.RGB{R: .63, G: .68, B: .66})

	c.FillRect(margin, headerEnd, sheetW-2*margin, 1, colorlab.RGB{R: .58, G: .56, B: .49})
}

func drawFooter(c *Canvas, p palette.Palette) {
	ink := colorlab.RGB{R: .055, G: .075, B: .095}
	cream := colorlab.RGB{R: .965, G: .950, B: .905}
	soft := colorlab.RGB{R: .62, G: .66, B: .64}
	c.FillRoundRect(margin, footerY, sheetW-2*margin, 104, 14, ink, 1)

	c.Text(margin+22, footerY+15, "LIGHTNESS LADDER", 2, cream)
	c.Text(margin+22, footerY+36, "DARK TO LIGHT / SAME IN ALL VIEWS", 2, soft)
	for i, cat := range p.Categories {
		gray := colorlab.Simulate(cat.Color, colorlab.Grayscale)
		x := margin + 22 + float64(i)*58
		y := footerY + 62
		c.FillRoundRect(x, y, 46, 26, 5, gray, 1)
		labelColor := ink
		if gray.Luminance() < .3 {
			labelColor = cream
		}
		c.Text(x+10, y+6, cat.ID, 2, labelColor)
	}
	c.Text(margin+22+4*58, footerY+68, fmt.Sprintf("DL* %.0f", p.MinDeltaLStar()), 2, soft)

	keyX := margin + 372
	c.Text(keyX, footerY+15, "WIDTH + SYMBOL KEY", 2, cream)
	c.Text(keyX, footerY+36, "THICKER = LIGHTER / SHAPE CHANGES TOO", 2, soft)
	c.FillRoundRect(keyX, footerY+57, 372, 34, 7, cream, 1)
	drawSymbolSamples(c, keyX+16, footerY+74, p)

	cmdX := sheetW - margin - 520
	c.Text(cmdX, footerY+15, "SWITCH PALETTE SPACE", 2, cream)
	c.Text(cmdX, footerY+36, "-SPACE OKLCH   /   -SPACE CIELCH", 2, soft)
	c.Text(cmdX, footerY+61, "SAME LADDER, DIFFERENT PERCEPTUAL SPACE", 2, soft)
}
