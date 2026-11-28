package render

import (
	"fmt"

	"routepalette/internal/colorlab"
	"routepalette/internal/palette"
)

type Rect struct {
	X, Y, W, H float64
}

type routeSpec struct {
	line     []Point
	stations []Point
}

var routes = []routeSpec{
	{
		line:     []Point{{0, .14}, {.27, .14}, {.36, .22}, {.60, .22}, {.69, .13}, {1, .13}},
		stations: []Point{{.16, .14}, {.48, .22}, {.84, .13}},
	},
	{
		line:     []Point{{0, .39}, {.22, .39}, {.31, .49}, {.56, .49}, {.70, .38}, {1, .38}},
		stations: []Point{{.20, .39}, {.50, .49}, {.84, .38}},
	},
	{
		line:     []Point{{0, .64}, {.20, .64}, {.31, .75}, {.63, .75}, {.73, .64}, {1, .64}},
		stations: []Point{{.16, .64}, {.48, .75}, {.84, .64}},
	},
	{
		line:     []Point{{0, .88}, {.16, .88}, {.29, .78}, {.62, .78}, {.76, .88}, {1, .88}},
		stations: []Point{{.12, .88}, {.48, .78}, {.86, .88}},
	},
}

func mapPoints(rect Rect, normalized []Point) []Point {
	out := make([]Point, len(normalized))
	for i, p := range normalized {
		out[i] = Point{X: rect.X + p.X*rect.W, Y: rect.Y + p.Y*rect.H}
	}
	return out
}

func drawRouteMap(c *Canvas, rect Rect, p palette.Palette, kind colorlab.CVD) {
	paper := colorlab.RGB{R: 0.992, G: 0.984, B: 0.961}
	c.FillRoundRect(rect.X, rect.Y+3, rect.W, rect.H, 12, colorlab.RGB{R: .05, G: .07, B: .09}, .10)
	c.FillRoundRect(rect.X, rect.Y, rect.W, rect.H, 12, colorlab.RGB{R: .56, G: .55, B: .49}, .18)
	c.FillRoundRect(rect.X+1, rect.Y+1, rect.W-2, rect.H-2, 11, paper, 1)

	for i, cat := range p.Categories {
		col := cat.ColorAt(kind)
		line := mapPoints(rect, routes[i].line)
		phase := float64(i) * 7
		c.Line(line, cat.Width, col, cat.Pattern, phase)
	}
	for i, cat := range p.Categories {
		col := cat.ColorAt(kind)
		stations := mapPoints(rect, routes[i].stations)
		for _, station := range stations {
			drawSymbol(c, station, cat.Symbol, cat.Width+11, col, paper)
		}
	}
	for i, cat := range p.Categories {
		start := mapPoints(rect, routes[i].line[:1])[0]
		chipColor := cat.ColorAt(kind)
		textColor := p.Background
		if chipColor.Luminance() > 0.28 {
			textColor = p.Ink
		}
		c.FillRoundRect(start.X+8, start.Y-13, 30, 26, 6, chipColor, 1)
		c.Text(start.X+16, start.Y-7, cat.ID, 2, textColor)
	}
}

func drawSymbol(c *Canvas, center Point, shape palette.Symbol, size float64, fill, paper colorlab.RGB) {
	r := size / 2
	c.FillCircle(center.X, center.Y, r+4, paper)
	outline := colorlab.RGB{R: .06, G: .08, B: .10}
	drawShape(c, center, shape, r+1.4, outline)
	drawShape(c, center, shape, r, fill)
}

func drawShape(c *Canvas, center Point, shape palette.Symbol, r float64, col colorlab.RGB) {
	switch shape {
	case palette.Circle:
		c.FillCircle(center.X, center.Y, r, col)
	case palette.Triangle:
		c.FillPolygon([]Point{
			{X: center.X, Y: center.Y - r},
			{X: center.X + r*.94, Y: center.Y + r*.78},
			{X: center.X - r*.94, Y: center.Y + r*.78},
		}, col)
	case palette.Square:
		s := r * .82
		c.FillPolygon([]Point{
			{X: center.X - s, Y: center.Y - s},
			{X: center.X + s, Y: center.Y - s},
			{X: center.X + s, Y: center.Y + s},
			{X: center.X - s, Y: center.Y + s},
		}, col)
	case palette.Diamond:
		c.FillPolygon([]Point{
			{X: center.X, Y: center.Y - r},
			{X: center.X + r, Y: center.Y},
			{X: center.X, Y: center.Y + r},
			{X: center.X - r, Y: center.Y},
		}, col)
	}
}

func drawPanel(c *Canvas, rect Rect, title, tag string, p palette.Palette, kind colorlab.CVD) {
	card := colorlab.RGB{R: .982, G: .972, B: .945}
	c.FillRoundRect(rect.X, rect.Y+6, rect.W, rect.H, 18, colorlab.RGB{R: .04, G: .05, B: .06}, .10)
	c.FillRoundRect(rect.X, rect.Y, rect.W, rect.H, 18, card, 1)
	c.FillRoundRect(rect.X, rect.Y, rect.W, 5, 2, p.Categories[0].ColorAt(kind), 1)

	c.Text(rect.X+18, rect.Y+18, title, 3, p.Ink)
	tagColor := colorlab.RGB{R: .90, G: .88, B: .82}
	tagW := TextWidth(tag, 2) + 18
	c.FillRoundRect(rect.X+rect.W-tagW-18, rect.Y+17, tagW, 24, 5, tagColor, 1)
	c.TextRight(rect.X+rect.W-27, rect.Y+24, tag, 2, p.Muted)

	mapRect := Rect{X: rect.X + 16, Y: rect.Y + 54, W: rect.W - 32, H: rect.H - 72}
	drawRouteMap(c, mapRect, p, kind)
}

func drawAuditPanel(c *Canvas, rect Rect, p palette.Palette) {
	ink := colorlab.RGB{R: .055, G: .075, B: .095}
	cream := colorlab.RGB{R: .965, G: .950, B: .905}
	soft := colorlab.RGB{R: .63, G: .66, B: .65}
	c.FillRoundRect(rect.X, rect.Y+6, rect.W, rect.H, 18, colorlab.RGB{R: .04, G: .05, B: .06}, .14)
	c.FillRoundRect(rect.X, rect.Y, rect.W, rect.H, 18, ink, 1)

	c.Text(rect.X+18, rect.Y+18, "ENCODING AUDIT", 3, cream)
	c.TextRight(rect.X+rect.W-18, rect.Y+20, fmt.Sprintf("DL* %.0f / REDUNDANT", p.MinDeltaLStar()), 2, soft)
	c.FillRect(rect.X+18, rect.Y+45, rect.W-36, 1, soft)

	rowY := rect.Y + 60
	for i, cat := range p.Categories {
		y := rowY + float64(i)*52
		c.FillRoundRect(rect.X+18, y+3, 28, 28, 6, cat.Color, 1)
		c.Text(rect.X+24, y+11, cat.ID, 2, ink)
		c.Text(rect.X+56, y+3, cat.Name, 2, cream)

		lineY := y + 18
		startX := rect.X + 174
		endX := rect.X + rect.W - 122
		line := []Point{{X: startX, Y: lineY}, {X: endX, Y: lineY}}
		c.StrokePath(line, cat.Width, colorlab.Simulate(cat.Color, colorlab.Grayscale), 1, cat.Pattern, 0)
		drawSymbol(c, Point{X: rect.X + rect.W - 92, Y: lineY}, cat.Symbol, cat.Width+10,
			colorlab.Simulate(cat.Color, colorlab.Grayscale), ink)

		spec := fmt.Sprintf("W%02.0f", cat.Width)
		c.TextRight(rect.X+rect.W-18, y+4, spec, 2, soft)
	}

	baseY := rect.Y + rect.H - 86
	c.Text(rect.X+18, baseY, "MINIMUM SEPARATION", 2, soft)
	values := []struct {
		label string
		kind  colorlab.CVD
	}{
		{"PROTAN", colorlab.Protanopia},
		{"DEUTAN", colorlab.Deuteranopia},
		{"TRITAN", colorlab.Tritanopia},
	}
	for i, v := range values {
		x := rect.X + 18 + float64(i)*(rect.W-36)/3
		c.Text(x, baseY+20, v.label, 2, cream)
		c.Text(x, baseY+38, fmt.Sprintf("DE %.0f", p.MinDeltaE(v.kind)), 2, soft)
	}
}

func drawSymbolSamples(c *Canvas, x, y float64, p palette.Palette) {
	for i, cat := range p.Categories {
		px := x + float64(i)*84
		c.StrokePath([]Point{{X: px, Y: y}, {X: px + 46, Y: y}}, cat.Width*.8,
			colorlab.Simulate(cat.Color, colorlab.Grayscale), 1, cat.Pattern, 0)
		drawSymbol(c, Point{X: px + 58, Y: y}, cat.Symbol, cat.Width+9,
			colorlab.Simulate(cat.Color, colorlab.Grayscale), p.Background)
	}
}
