package main

import (
	"image/color"
	"math"
	"math/rand"
)

const (
	designW = 1280
	designH = 720
)

func RenderFrame(frame Frame, w, h, scale int) *Canvas {
	c := NewCanvas(designW, designH, scale)
	p := mangaPalette
	drawBackdrop(c, frame, p)
	drawSpeedLines(c, frame.Lines, p)
	frame.Figure.Draw(c, p)
	drawPhaseFX(c, frame, p)
	drawHUD(c, frame, p)
	drawPanelBorder(c, p)
	img := c.Downsample()
	if w != designW || h != designH {
		img = boxResize(img, w, h)
	}
	return &Canvas{W: w, H: h, Scale: 1, Img: img}
}

func drawBackdrop(c *Canvas, frame Frame, p Palette) {
	c.verticalGradient(p.PaperTop, p.PaperBottom)
	fig := frame.Figure
	c.FillEllipse(Vec2{fig.Chest.X + 20, fig.Chest.Y - 50}, Vec2{245, 265}, 0,
		color.RGBA{p.Red.R, p.Red.G, p.Red.B, 22})
	c.FillEllipse(Vec2{float64(c.W) * 0.5, float64(c.H) * 0.90},
		Vec2{float64(c.W) * 0.55, 120}, 0,
		color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 16})

	ground := float64(c.H) * 0.875
	c.FillPolygon([]Vec2{
		{0, ground}, {float64(c.W), ground},
		{float64(c.W), float64(c.H)}, {0, float64(c.H)},
	}, color.RGBA{184, 173, 150, 55})
	c.FillConicalCapsule(Vec2{40, ground}, Vec2{float64(c.W) - 40, ground},
		3, 3, color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 130})

	rng := rand.New(rand.NewSource(77193))
	for i := 0; i < 720; i++ {
		x := rng.Float64() * float64(c.W)
		y := rng.Float64() * float64(c.H)
		edge := math.Min(math.Min(x, float64(c.W)-x), math.Min(y, float64(c.H)-y))
		if edge > 165 && rng.Float64() < 0.86 {
			continue
		}
		r := 0.55 + rng.Float64()*1.5
		c.FillCircle(Vec2{x, y}, r, color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, uint8(8 + rng.Float64()*18)})
	}
}

func drawSpeedLines(c *Canvas, lines []SpeedLine, p Palette) {
	for _, line := range lines {
		base := p.Ink
		if line.Tint == 1 {
			base = p.RedDark
		}
		col := color.RGBA{base.R, base.G, base.B, uint8(clamp(line.Alpha*255, 0, 255))}
		c.FillTaperedPolyline(line.Points, line.Widths, col)
		if len(line.Points) > 3 {
			i := len(line.Points) / 3
			c.FillConicalCapsule(line.Points[i], line.Points[i+1],
				line.Widths[i]*0.46, line.Widths[i+1]*0.36,
				color.RGBA{p.Paper.R, p.Paper.G, p.Paper.B, uint8(line.Alpha * 95)})
		}
	}
}

func drawPhaseFX(c *Canvas, frame Frame, p Palette) {
	switch frame.Phase {
	case PhaseCharge:
		drawChargeFX(c, frame, p)
	case PhaseDash:
		drawDashFX(c, frame, p)
	case PhaseStop:
		drawStopFX(c, frame, p)
	}
}

func drawChargeFX(c *Canvas, frame Frame, p Palette) {
	fist := frame.Figure.Fists[1]
	for i, radius := range []float64{36, 49, 64} {
		start := -1.1 + float64(i)*0.65
		drawArc(c, fist, radius, start, start+math.Pi*1.28,
			3.2-float64(i)*0.55, []color.RGBA{
				{p.Gold.R, p.Gold.G, p.Gold.B, 215},
				{p.Red.R, p.Red.G, p.Red.B, 205},
				{p.Ink.R, p.Ink.G, p.Ink.B, 160},
			}[i])
	}
	rng := rand.New(rand.NewSource(3932))
	for i := 0; i < 22; i++ {
		a := rng.Float64() * math.Pi * 2
		r := 48 + rng.Float64()*72
		pos := fist.Add(Vec2{math.Cos(a) * r, math.Sin(a) * r})
		size := 1.2 + rng.Float64()*2.8
		col := p.Gold
		if i%4 == 0 {
			col = p.Red
		}
		col.A = uint8(120 + rng.Float64()*110)
		c.FillCircle(pos, size, col)
	}
}

func drawArc(c *Canvas, center Vec2, radius, from, to, width float64, col color.RGBA) {
	n := 24
	points := make([]Vec2, n)
	widths := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		a := lerp(from, to, t)
		points[i] = center.Add(Vec2{math.Cos(a) * radius, math.Sin(a) * radius})
		widths[i] = width * (0.35 + math.Sin(t*math.Pi)*0.8)
	}
	c.FillTaperedPolyline(points, widths, col)
}
