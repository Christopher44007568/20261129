package main

import "math"

type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }

func (r Rect) IntersectsCircle(cx, cy, radius float64) bool {
	nx := math.Max(r.X, math.Min(cx, r.Right()))
	ny := math.Max(r.Y, math.Min(cy, r.Bottom()))
	return math.Hypot(cx-nx, cy-ny) < radius
}

type panelStyle struct {
	fill      HUDColor
	border    HUDColor
	radius    float64
	width     float64
	opacity   float64
	corner    HUDColor
	cornerLen float64
}

func drawPanel(c *Canvas, x, y, w, h float64, style panelStyle) {
	op := clamp01(style.opacity)
	shadow := RGB(0x000000).WithAlpha(0.46 * op)
	c.FillRoundedRect(x+2, y+4, w, h, style.radius, shadow)
	c.FillRoundedRect(x, y, w, h, style.radius, style.fill.ScaleAlpha(op))
	c.FillRoundedRect(x+2, y+2, w-4, h-4, math.Max(0, style.radius-2), style.fill.ScaleAlpha(op*0.38))

	if style.width > 0 && style.border.A > 0 {
		c.StrokeRoundedRect(x, y, w, h, style.radius, style.width, style.border.ScaleAlpha(op))
	}
	if style.corner.A > 0 && style.cornerLen > 0 {
		drawCornerTicks(c, x, y, w, h, style.cornerLen, style.corner.ScaleAlpha(op*0.82))
	}
}

func drawCornerTicks(c *Canvas, x, y, w, h, length float64, col HUDColor) {
	const inset = 5.0
	x0, y0 := x+inset, y+inset
	x1, y1 := x+w-inset, y+h-inset
	c.Line(x0, y0, x0+length, y0, 1.4, col)
	c.Line(x0, y0, x0, y0+length, 1.4, col)
	c.Line(x1, y0, x1-length, y0, 1.4, col)
	c.Line(x1, y0, x1, y0+length, 1.4, col)
	c.Line(x0, y1, x0+length, y1, 1.4, col)
	c.Line(x0, y1, x0, y1-length, 1.4, col)
	c.Line(x1, y1, x1-length, y1, 1.4, col)
	c.Line(x1, y1, x1, y1-length, 1.4, col)
}

func drawWarning(c *Canvas, frame Frame) {
	spec := specFor(LayerWarning)
	jx, jy := warningJitter(frame)
	x, y := 32.0+float64(jx), 208.0+float64(jy)
	const w, h = 252.0, 116.0
	urgency := pulseAt(frame, 1)

	border := colWarning.WithAlpha(0.62 + 0.30*urgency)
	drawPanel(c, x, y, w, h, panelStyle{
		fill:      colPanel,
		border:    border,
		radius:    7,
		width:     2,
		opacity:   spec.Opacity,
		corner:    colWarningHot,
		cornerLen: 7,
	})

	// A compact alert rail and outlined warning glyph establish priority even
	// when the accent hue is removed.
	c.FillRoundedRect(x+6, y+13, 3, h-26, 1.5, colWarning.ScaleAlpha(0.72))
	c.StrokePolyline([]Point{
		{X: x + 32, Y: y + 49},
		{X: x + 14, Y: y + 82},
		{X: x + 50, Y: y + 82},
		{X: x + 32, Y: y + 49},
	}, 2.2, colWarning.ScaleAlpha(0.88))
	c.FillRect(x+31, y+59, 2.4, 11, colWarningHot.ScaleAlpha(0.96))
	c.FillCircle(x+32.2, y+75.5, 1.5, colWarningHot.ScaleAlpha(0.96))

	titleAlpha := 0.91 + 0.09*pulseAt(frame, 2)
	title := TextStyle{
		Color:      colWarningHot.ScaleAlpha(titleAlpha),
		Scale:      spec.TypeScale,
		Outline:    spec.Outline,
		OutlineCol: colInk.WithAlpha(0.92),
	}
	c.Text(int(x+54), int(y+14), "MISSILE", title)
	c.Text(int(x+54), int(y+41), "LOCK", title)

	action := TextStyle{
		Color:      colWarning.WithAlpha(0.96),
		Scale:      2,
		Outline:    1,
		OutlineCol: colInk.WithAlpha(0.85),
	}
	c.Text(int(x+54), int(y+84), "EVASIVE ACTION", action)

	// Short acceleration ticks on the right edge read as motion without
	// shifting the text or entering the weapon-sight zone.
	for i := 0; i < 3; i++ {
		alpha := 0.20 + 0.38*float64((frame.Index+i)%3)/2
		yy := y + 25 + float64(i*15)
		c.Line(x+w-16, yy, x+w-7, yy, 1.6, colWarning.ScaleAlpha(alpha))
	}
}

func drawObjective(c *Canvas, frame Frame) {
	spec := specFor(LayerObjective)
	const x, y, w, h = 300.0, 26.0, 360.0, 84.0
	drawPanel(c, x, y, w, h, panelStyle{
		fill:      colPanelSoft,
		border:    colObjective.WithAlpha(0.70),
		radius:    7,
		width:     1.8,
		opacity:   spec.Opacity,
		corner:    colObjectHi,
		cornerLen: 6,
	})

	title := TextStyle{
		Color:      colObjectHi,
		Scale:      spec.TypeScale,
		Outline:    spec.Outline,
		OutlineCol: colInk.WithAlpha(0.90),
	}
	c.TextCentered(HUDWidth/2, int(y+17), "OBJECTIVE", title)
	c.TextCentered(HUDWidth/2, int(y+43), "REACH LZ ECHO", TextStyle{
		Color:      colObjective,
		Scale:      2,
		Outline:    1,
		OutlineCol: colInk.WithAlpha(0.90),
	})

	bob := math.Round(math.Sin(2*math.Pi*frame.Phase) * spec.MotionAmplitude)
	cx := 480.0
	cy := 176.0 + bob
	ringPulse := pulseAt(frame, 1)
	c.StrokeCircle(cx, cy, 13.5+ringPulse*1.3, 1.2, colObjective.WithAlpha(0.12))
	c.StrokeCircle(cx, cy, 9.5, 2.0, colObjective.WithAlpha(0.92))
	c.FillCircle(cx, cy, 1.8, colObjectHi.WithAlpha(0.95))
	chevron := []Point{
		{X: cx - 8, Y: cy + 17},
		{X: cx, Y: cy + 25},
		{X: cx + 8, Y: cy + 17},
	}
	c.StrokePolyline(chevron, 2.2, colObjective.WithAlpha(0.88))
	c.Line(cx, cy+11, cx, cy+16, 1.4, colObjective.WithAlpha(0.56))
}

func drawAuxiliary(c *Canvas, frame Frame) {
	spec := specFor(LayerAuxiliary)
	hint := TextStyle{Color: colAuxDim.WithAlpha(0.48), Scale: 1}
	c.Text(20, 21, "HINT: USE COVER", hint)

	const x, y, w, h = 20.0, 488.0, 220.0, 99.0
	drawPanel(c, x, y, w, h, panelStyle{
		fill:      colPanel,
		border:    colAuxDim.WithAlpha(0.48),
		radius:    5,
		width:     1.2,
		opacity:   spec.Opacity,
		corner:    colAux.WithAlpha(0.52),
		cornerLen: 4,
	})

	c.Text(int(x+12), int(y+14), "STATUS", TextStyle{
		Color: colAux.WithAlpha(0.84),
		Scale: 1,
	})
	c.Line(x+12, y+27, x+w-12, y+27, 1, colAuxDim.WithAlpha(0.26))

	rows := []struct {
		label string
		value string
	}{
		{"FUEL", "78%"},
		{"SIG", "4/5"},
		{"ALT", "120 M"},
	}
	for i, row := range rows {
		yy := int(y + 40 + float64(i*19))
		c.Text(int(x+12), yy, row.label, TextStyle{Color: colAuxDim.WithAlpha(0.72), Scale: 1})
		c.Text(int(x+66), yy, row.value, TextStyle{Color: colAux.WithAlpha(0.88), Scale: 1})
	}

	// The slow telemetry scan is deliberately low contrast and confined to
	// the secondary card.
	scanY := y + 31 + float64((frame.Index*9)%66)
	c.FillRect(x+7, scanY, w-14, 1, colAux.WithAlpha(0.10))
	c.FillRect(x+7, scanY+1, w-14, 1, RGB(0x000000).WithAlpha(0.12))
}

func drawCrosshair(c *Canvas, frame Frame) {
	const cx, cy = CrosshairX, CrosshairY
	dotPulse := 0.5 + 0.5*math.Cos(2*math.Pi*frame.Phase)

	// A dark halo protects the reticle from a bright horizon or objective
	// beacon without adding hue.
	c.StrokeCircle(cx, cy, 34, 4.5, RGB(0x000000).WithAlpha(0.32))
	c.StrokeCircle(cx, cy, 34, 2.0, colWhite.WithAlpha(0.98))

	c.Line(cx, cy-34, cx, cy-19, 2.3, colWhite.WithAlpha(1))
	c.Line(cx, cy+19, cx, cy+34, 2.3, colWhite.WithAlpha(1))
	c.Line(cx-34, cy, cx-19, cy, 2.3, colWhite.WithAlpha(1))
	c.Line(cx+19, cy, cx+34, cy, 2.3, colWhite.WithAlpha(1))

	c.FillCircle(cx, cy, 2.0+0.22*dotPulse, colWhite.WithAlpha(0.98))
	c.StrokeCircle(cx, cy, 3.1, 0.9, RGB(0x000000).WithAlpha(0.62))
}

func layerBounds(id LayerID, frame Frame) Rect {
	switch id {
	case LayerWarning:
		jx, jy := warningJitter(frame)
		return Rect{X: 32 + float64(jx) - 2, Y: 208 + float64(jy) - 2, W: 256, H: 120}
	case LayerObjective:
		bob := math.Round(math.Sin(2*math.Pi*frame.Phase) * specFor(LayerObjective).MotionAmplitude)
		return Rect{X: 300, Y: 26, W: 360, H: 184 + bob}
	case LayerAuxiliary:
		return Rect{X: 20, Y: 21, W: 220, H: 566}
	default:
		return Rect{
			X: CrosshairX - 36,
			Y: CrosshairY - 36,
			W: 72,
			H: 72,
		}
	}
}
