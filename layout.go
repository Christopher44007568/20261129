package main

const (
	canvasW = 1920
	canvasH = 1260

	graphPanelX = 42
	graphPanelY = 118
	graphPanelW = 1268
	graphPanelH = 800

	previewPanelX = 1330
	previewPanelY = 118
	previewPanelW = 548
	previewPanelH = 800

	ledgerPanelX = 42
	ledgerPanelY = 938
	ledgerPanelW = 1836
	ledgerPanelH = 292

	graphOriginX = graphPanelX + 22
	graphOriginY = graphPanelY + 55
)

func drawPanel(c *Canvas, x, y, w, h float64, fill RGBA) {
	c.RoundRect(x+3, y+5, w, h, 22, rgba(0, 0, 0, 100))
	c.RoundRect(x, y, w, h, 22, fill)
	c.StrokeRoundRect(x, y, w, h, 22, 1, rgba(126, 158, 175, 52))
}

func drawTag(c *Canvas, x, y int, text string, fg, bg RGBA) int {
	w := TextWidth(text, 1) + 14
	h := 15
	c.RoundRect(float64(x), float64(y), float64(w), float64(h), 6, bg)
	c.Text(x+7, y+4, 1, fg, text)
	return w
}

func drawDot(c *Canvas, x, y, r float64, color RGBA) {
	c.Circle(x, y, r+1.5, rgba(0, 0, 0, 120))
	c.Circle(x, y, r, color)
}
