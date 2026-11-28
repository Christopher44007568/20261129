package timeline

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
)

var (
	bgTop       = HexColor(0x07101F, 255)
	bgBottom    = HexColor(0x0B1628, 255)
	panelFill   = HexColor(0x101B2E, 255)
	panelStroke = HexColor(0x243653, 255)
	plotFill    = HexColor(0x0A1424, 230)
	gridColor   = HexColor(0x29405E, 95)
	laneGhost   = HexColor(0x8AA4C8, 38)
	ink         = HexColor(0xF1F7FF, 255)
	inkMuted    = HexColor(0x8CA1C0, 255)
	inkDim      = HexColor(0x5C718E, 255)
	labelFill   = HexColor(0x0C1729, 244)
	labelShadow = HexColor(0x020711, 110)
	red         = HexColor(0xFB7185, 255)
	redDim      = HexColor(0x7F2337, 190)
	green       = HexColor(0x86EFAC, 255)
)

type FrameMeta struct {
	Width       int
	Height      int
	Index       int
	Total       int
	Kicker      string
	Subtitle    string
	Footnote    string
	StatusLabel string
}

func RenderFrame(scene Scene, layout Layout, meta FrameMeta) *image.RGBA {
	if meta.Width <= 0 {
		meta.Width = 1600
	}
	if meta.Height <= 0 {
		meta.Height = 1000
	}
	if meta.Total <= 0 {
		meta.Total = 3
	}
	if meta.StatusLabel == "" {
		meta.StatusLabel = strings.ToUpper(strings.ReplaceAll(layout.Mode.String(), "-", " "))
	}

	c := NewCanvas(meta.Width, meta.Height, 2)
	c.FillAll(bgTop)
	c.VerticalGradient(Rect{X: 0, Y: 0, W: float64(meta.Width), H: float64(meta.Height)}, bgTop, bgBottom)
	drawAmbient(c, meta)
	drawHeader(c, layout, meta)
	drawPanel(c, layout)
	drawGrid(c, scene, layout)
	drawLanes(c, scene, layout)
	drawEventAnchors(c, scene, layout)
	drawLeaders(c, scene, layout)
	drawLabels(c, scene, layout)
	drawLegend(c, scene, layout)
	drawCursor(c, layout)
	drawAxis(c, layout)
	drawFooter(c, layout, meta)
	return c.Finish()
}

func drawAmbient(c *Canvas, meta FrameMeta) {
	w := float64(meta.Width)
	h := float64(meta.Height)
	c.Circle(Vec2{X: w * 0.18, Y: h * 0.10}, 280, HexColor(0x1B3A5A, 40))
	c.Circle(Vec2{X: w * 0.88, Y: h * 0.24}, 210, HexColor(0x0E4A54, 28))
	c.Circle(Vec2{X: w * 0.55, Y: h * 1.02}, 340, HexColor(0x24325D, 28))
}

func drawHeader(c *Canvas, layout Layout, meta FrameMeta) {
	modeColor := modeAccent(layout.Mode)
	c.FillRoundRect(Rect{X: 64, Y: 56, W: 5, H: 15}, 2.5, modeColor)
	c.Text(80, 55, 2, inkMuted, meta.Kicker)
	c.Text(64, 82, 5, ink, "MULTI-TIMELINE FIELD")
	c.Text(66, 135, 2, inkMuted, meta.Subtitle)

	c.Line(Vec2{X: 1196, Y: 50}, Vec2{X: 1196, Y: 158}, 1, panelStroke)
	c.TextRight(1536, 54, 2, inkDim, fmt.Sprintf("FRAME %02d / %02d", meta.Index, meta.Total))

	status := meta.StatusLabel
	pillWidth := float64(TextWidth(status, 2)) + 34
	pillX := 1536 - pillWidth
	c.FillRoundRect(Rect{X: pillX, Y: 82, W: pillWidth, H: 35}, 17.5, WithAlpha(modeColor, 30))
	c.StrokeRoundRect(Rect{X: pillX, Y: 82, W: pillWidth, H: 35}, 17.5, 1, WithAlpha(modeColor, 170))
	c.FillRoundRect(Rect{X: pillX + 13, Y: 96, W: 7, H: 7}, 3.5, modeColor)
	c.Text(pillX+28, 92, 2, modeColor, status)

	summary := fmt.Sprintf("%02d VISIBLE  /  %02d HIDDEN", layout.VisibleCount, layout.HiddenCount)
	c.TextRight(1536, 129, 2, ink, summary)
	second := fmt.Sprintf("%02d CONFLICTS", layout.ConflictCount)
	secondColor := green
	if layout.ConflictCount > 0 {
		secondColor = red
	}
	c.TextRight(1536, 151, 1, secondColor, second)
	c.TextRight(1448, 151, 1, inkDim, fmt.Sprintf("%02d ANCHORS", len(layout.Placements)))
}

func drawPanel(c *Canvas, layout Layout) {
	panel := Rect{X: 40, Y: 176, W: 1520, H: 796}
	c.FillRoundRect(Rect{X: panel.X + 2, Y: panel.Y + 7, W: panel.W, H: panel.H}, 24, labelShadow)
	c.FillRoundRect(panel, 24, panelFill)
	c.StrokeRoundRect(panel, 24, 1, panelStroke)

	plotBack := layout.Config.Plot.Expand(13)
	plotBack.Y -= 2
	plotBack.H += 4
	c.FillRoundRect(plotBack, 16, plotFill)
	c.StrokeRoundRect(plotBack, 16, 1, HexColor(0x20344E, 150))

	c.FillRoundRect(Rect{X: 64, Y: 204, W: 118, H: 4}, 2, modeAccent(layout.Mode))
	c.Text(64, 218, 1, inkDim, "WORLD TIME COORDINATE SYSTEM")
}

func drawGrid(c *Canvas, scene Scene, layout Layout) {
	plot := layout.Config.Plot
	start := math.Ceil(layout.View.TimeStart/10) * 10
	for t := start; t <= layout.View.TimeEnd+1e-9; t += 10 {
		x := layout.View.Project(t)
		alpha := uint8(75)
		if math.Mod(t, 20) == 0 {
			alpha = 110
		}
		c.Line(Vec2{X: x, Y: plot.Y}, Vec2{X: x, Y: plot.Bottom()}, 1, WithAlpha(gridColor, alpha))
	}
	for i := 0; i <= 4; i++ {
		y := plot.Y + float64(i)*plot.H/4
		c.Line(Vec2{X: plot.X, Y: y}, Vec2{X: plot.Right(), Y: y}, 1, WithAlpha(gridColor, 35))
	}
	_ = scene
}

func drawLanes(c *Canvas, scene Scene, layout Layout) {
	plot := layout.Config.Plot
	for i, tl := range scene.Timelines {
		y := layout.Config.LaneYs[i]
		c.Line(Vec2{X: plot.X, Y: y}, Vec2{X: plot.Right(), Y: y}, 2, WithAlpha(tl.Color, 165))
		c.Line(Vec2{X: plot.X, Y: y + 2}, Vec2{X: plot.Right(), Y: y + 2}, 1, laneGhost)
		c.Circle(Vec2{X: plot.X, Y: y}, 3, WithAlpha(tl.Color, 220))
		c.Circle(Vec2{X: plot.Right(), Y: y}, 3, WithAlpha(tl.Color, 160))

		c.FillRoundRect(Rect{X: 64, Y: y - 15, W: 4, H: 30}, 2, tl.Color)
		c.Text(80, y-24, 2, ink, tl.Name)
		c.Text(80, y-3, 1, inkDim, fmt.Sprintf("TRACK %02d / WORLD LINE", i+1))
	}
}

func drawEventAnchors(c *Canvas, scene Scene, layout Layout) {
	for _, p := range layout.Placements {
		tl, _ := scene.TimelineByID(p.TimelineID)
		col := tl.Color
		if !p.Visible {
			c.Diamond(p.Anchor, 3.5, HexColor(0x0A1424, 255))
			c.Ring(p.Anchor, 4.5, 1, WithAlpha(col, 120))
			continue
		}
		c.Diamond(p.Anchor, 6.5, HexColor(0x07101D, 255))
		c.Diamond(p.Anchor, 4.5, col)
		if p.Focus {
			c.Ring(p.Anchor, 11, 1.5, WithAlpha(modeAccent(layout.Mode), 210))
		}
	}
}

func drawLeaders(c *Canvas, scene Scene, layout Layout) {
	for _, p := range layout.Placements {
		if !p.Visible {
			continue
		}
		tl, _ := scene.TimelineByID(p.TimelineID)
		start := leaderEndpoint(p.Box, p.Anchor)
		col := WithAlpha(tl.Color, uint8(175*clamp(p.Alpha, 0.2, 1)))
		c.Line(p.Anchor, start, 3, HexColor(0x030A14, 160))
		c.Line(p.Anchor, start, 1, col)
		c.Circle(start, 2.2, WithAlpha(tl.Color, 210))
	}
}

func leaderEndpoint(box Rect, anchor Vec2) Vec2 {
	if anchor.Y >= box.Bottom() {
		return Vec2{X: clamp(anchor.X, box.X+10, box.Right()-10), Y: box.Bottom()}
	}
	if anchor.Y <= box.Y {
		return Vec2{X: clamp(anchor.X, box.X+10, box.Right()-10), Y: box.Y}
	}
	if anchor.X < box.X {
		return Vec2{X: box.X, Y: clamp(anchor.Y, box.Y+8, box.Bottom()-8)}
	}
	return Vec2{X: box.Right(), Y: clamp(anchor.Y, box.Y+8, box.Bottom()-8)}
}

func drawLabels(c *Canvas, scene Scene, layout Layout) {
	for _, p := range layout.Placements {
		if !p.Visible {
			continue
		}
		tl, _ := scene.TimelineByID(p.TimelineID)
		a := clamp(p.Alpha, 0.1, 1)
		box := p.Box
		c.FillRoundRect(Rect{X: box.X + 1, Y: box.Y + 4, W: box.W, H: box.H}, 8, WithAlpha(labelShadow, uint8(130*a)))
		c.FillRoundRect(box, 8, WithAlpha(labelFill, uint8(248*a)))
		border := WithAlpha(tl.Color, uint8(170*a))
		if p.Conflict {
			border = WithAlpha(red, 255)
			c.FillRoundRect(box, 8, WithAlpha(red, 18))
		}
		c.StrokeRoundRect(box, 8, 1.25, border)
		c.FillRoundRect(Rect{X: box.X + 1, Y: box.Y + 7, W: 3, H: box.H - 14}, 1.5, WithAlpha(tl.Color, uint8(235*a)))

		titleColor := WithAlpha(ink, uint8(255*a))
		metaColor := WithAlpha(inkMuted, uint8(230*a))
		c.Text(box.X+14, box.Y+9, 2, titleColor, p.Label)
		c.Text(box.X+14, box.Y+27, 1, metaColor, fmt.Sprintf("T+%04.1f MIN", p.WorldTime))
		priority := fmt.Sprintf("P%d", p.Priority)
		c.TextRight(box.Right()-11, box.Y+28, 1, WithAlpha(tl.Color, uint8(225*a)), priority)
		if p.Focus {
			c.TextRight(box.Right()-11, box.Y+9, 1, WithAlpha(modeAccent(layout.Mode), uint8(230*a)), "FOCUS")
		}
		if p.Conflict {
			c.FillRect(Rect{X: box.Right() - 15, Y: box.Y + 8, W: 6, H: 6}, red)
		}
	}
}

func drawLegend(c *Canvas, scene Scene, layout Layout) {
	box := layout.Config.Legend
	accent := modeAccent(layout.Mode)
	c.FillRoundRect(Rect{X: box.X + 2, Y: box.Y + 5, W: box.W, H: box.H}, 16, labelShadow)
	c.FillRoundRect(box, 16, HexColor(0x0D192B, 252))
	c.StrokeRoundRect(box, 16, 1, HexColor(0x2A405E, 230))
	c.FillRoundRect(Rect{X: box.X + 16, Y: box.Y + 16, W: 4, H: 16}, 2, accent)
	c.Text(box.X+29, box.Y+15, 2, ink, "LEGEND")
	c.Text(box.X+17, box.Y+38, 1, inkDim, "ATOMIC / NEVER SPLIT")
	c.Line(Vec2{X: box.X + 16, Y: box.Y + 56}, Vec2{X: box.Right() - 16, Y: box.Y + 56}, 1, panelStroke)

	c.Text(box.X+17, box.Y+70, 1, inkDim, "TIMELINES")
	for i, tl := range scene.Timelines {
		y := box.Y + 97 + float64(i)*52
		c.Line(Vec2{X: box.X + 18, Y: y}, Vec2{X: box.X + 62, Y: y}, 2, tl.Color)
		c.Diamond(Vec2{X: box.X + 40, Y: y}, 4.8, tl.Color)
		c.Text(box.X+74, y-10, 2, ink, tl.Name)
		c.Text(box.X+74, y+8, 1, inkDim, fmt.Sprintf("WORLD LINE %02d", i+1))
	}

	dividerY := box.Y + 315
	c.Line(Vec2{X: box.X + 16, Y: dividerY}, Vec2{X: box.Right() - 16, Y: dividerY}, 1, panelStroke)
	c.Text(box.X+17, dividerY+15, 1, inkDim, "MARK KEY")
	keyY := dividerY + 42
	keyX := box.X + 27
	keyText := box.X + 49

	c.Diamond(Vec2{X: keyX, Y: keyY + 7}, 5, inkMuted)
	c.Diamond(Vec2{X: keyX, Y: keyY + 7}, 2, HexColor(0x0D192B, 255))
	c.Text(keyText, keyY, 2, ink, "WORLD ANCHOR")

	c.DashedLine(Vec2{X: keyX, Y: keyY + 42}, Vec2{X: keyX, Y: keyY + 64}, 1.5, 4, 3, accent)
	c.Circle(Vec2{X: keyX, Y: keyY + 42}, 3, accent)
	c.Text(keyText, keyY+42, 2, ink, "FOCUS CURSOR")

	c.Line(Vec2{X: keyX - 7, Y: keyY + 84}, Vec2{X: keyX + 7, Y: keyY + 68}, 3, HexColor(0x030A14, 170))
	c.Line(Vec2{X: keyX - 7, Y: keyY + 84}, Vec2{X: keyX + 7, Y: keyY + 68}, 1, inkMuted)
	c.Circle(Vec2{X: keyX + 7, Y: keyY + 68}, 2, inkMuted)
	c.Text(keyText, keyY+76, 2, ink, "LEADER LINE")

	c.Ring(Vec2{X: keyX, Y: keyY + 112}, 5, 1, inkMuted)
	c.Line(Vec2{X: keyX - 2, Y: keyY + 110}, Vec2{X: keyX + 2, Y: keyY + 114}, 1, inkMuted)
	c.Text(keyText, keyY+105, 2, ink, "FORECAST HIDE")

	noteY := box.Bottom() - 44
	c.Line(Vec2{X: box.X + 16, Y: noteY - 10}, Vec2{X: box.Right() - 16, Y: noteY - 10}, 1, panelStroke)
	c.Text(box.X+17, noteY, 1, inkDim, "RESERVED RECTANGLE")
	c.TextRight(box.Right()-17, noteY, 1, WithAlpha(accent, 210), "ONE OBSTACLE")
}

func drawCursor(c *Canvas, layout Layout) {
	cursor := layout.Cursor
	if cursor == nil {
		return
	}
	accent := modeAccent(layout.Mode)
	plot := layout.Config.Plot
	c.DashedLine(Vec2{X: cursor.X, Y: plot.Y + 26}, Vec2{X: cursor.X, Y: plot.Bottom()}, 5, 5, 3, WithAlpha(accent, 18))
	c.DashedLine(Vec2{X: cursor.X, Y: plot.Y + 26}, Vec2{X: cursor.X, Y: plot.Bottom()}, 1.5, 5, 3, WithAlpha(ink, 150))

	chip := Rect{X: cursor.X - 54, Y: plot.Y + 3, W: 108, H: 23}
	c.FillRoundRect(chip, 11.5, HexColor(0x0A1424, 250))
	c.StrokeRoundRect(chip, 11.5, 1, WithAlpha(accent, 230))
	c.TextCenter(cursor.X, chip.Y+8, 1, ink, fmt.Sprintf("T+%04.1f", cursor.WorldTime))
	triangle := []Vec2{
		{X: cursor.X - 5, Y: chip.Bottom()},
		{X: cursor.X + 5, Y: chip.Bottom()},
		{X: cursor.X, Y: chip.Bottom() + 6},
	}
	c.Polygon(triangle, accent)
	c.Ring(Vec2{X: cursor.X, Y: cursor.Y}, 14, 1.5, WithAlpha(accent, 190))
	c.Ring(Vec2{X: cursor.X, Y: cursor.Y}, 18, 1, WithAlpha(accent, 85))
}

func drawAxis(c *Canvas, layout Layout) {
	plot := layout.Config.Plot
	axisY := plot.Bottom() + 11
	c.Line(Vec2{X: plot.X, Y: axisY}, Vec2{X: plot.Right(), Y: axisY}, 1, panelStroke)
	start := math.Ceil(layout.View.TimeStart/10) * 10
	for t := start; t <= layout.View.TimeEnd+1e-9; t += 10 {
		x := layout.View.Project(t)
		major := math.Mod(t, 20) == 0
		h := 4.0
		if major {
			h = 7
		}
		c.Line(Vec2{X: x, Y: axisY}, Vec2{X: x, Y: axisY + h}, 1, inkDim)
		if major {
			c.TextCenter(x, axisY+11, 1, inkDim, fmt.Sprintf("%02d", int(t)))
		}
	}
	c.TextRight(plot.X-22, axisY+11, 1, inkDim, "WORLD TIME / MIN")
}

func drawFooter(c *Canvas, layout Layout, meta FrameMeta) {
	y := 928.0
	c.Line(Vec2{X: 64, Y: y - 16}, Vec2{X: 1536, Y: y - 16}, 1, panelStroke)
	c.Text(64, y, 1, inkMuted, meta.Footnote)
	c.TextRight(1536, y, 1, inkDim, "PURE GO STD-LIB RASTER / NO GRAPHICS SDK")

	accent := modeAccent(layout.Mode)
	for i := 0; i < meta.Total; i++ {
		x := 1464 + float64(i)*16
		col := inkDim
		if i == meta.Index-1 {
			col = accent
		}
		c.FillRoundRect(Rect{X: x, Y: y + 15, W: 9, H: 3}, 1.5, col)
	}
}

func modeAccent(mode LayoutMode) color.RGBA {
	switch mode {
	case ModeBefore:
		return red
	case ModeAdjusted:
		return HexColor(0x67E8F9, 255)
	case ModeLowDensity:
		return HexColor(0xFDBA74, 255)
	default:
		return inkMuted
	}
}
