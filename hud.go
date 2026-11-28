package main

import (
	"fmt"
	"image/color"
	"math"
)

func drawHUD(c *Canvas, frame Frame, p Palette) {
	box := []Vec2{{34, 28}, {248, 28}, {238, 106}, {34, 106}}
	c.FillPolygon(box, color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 235})
	c.FillPolygon([]Vec2{{34, 28}, {47, 28}, {37, 106}, {34, 106}}, p.Red)
	DrawText(c, Vec2{60, 40}, 3.2, frame.Phase.Label(), p.Paper)
	speed := frame.Motion.Speed() / referenceSpeed
	DrawText(c, Vec2{60, 72}, 2.1, fmt.Sprintf("SPEED %.2f", speed), p.Paper)
	trackA := Vec2{60, 94}
	trackB := Vec2{215, 94}
	c.FillConicalCapsule(trackA, trackB, 2.5, 2.5,
		color.RGBA{244, 237, 217, 100})
	barB := trackA.Add(trackB.Sub(trackA).Mul(clamp(speed, 0, 1)))
	if barB.Sub(trackA).Len() > 2 {
		c.FillConicalCapsule(trackA, barB, 2.5, 2.5, p.Red)
	}

	drawVectorGauge(c, frame, p)
	DrawText(c, Vec2{40, float64(c.H) - 42}, 1.8,
		fmt.Sprintf("FRAME %02d  T %.2f", int(frame.Phase)+1, frame.Time), p.InkWash)
}

func drawVectorGauge(c *Canvas, frame Frame, p Palette) {
	center := Vec2{float64(c.W) - 108, 72}
	r := 50.0
	drawArc(c, center, r, 0, math.Pi*2, 1.2,
		color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 105})
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * math.Pi * 2
		d := Vec2{math.Cos(a), math.Sin(a)}
		length := 4.0
		if i%3 == 0 {
			length = 7
		}
		c.FillConicalCapsule(center.Add(d.Mul(r-length)), center.Add(d.Mul(r)),
			1.2, 1.2, p.InkWash)
	}
	dir := frame.Motion.Direction()
	speed := clamp(frame.Motion.Speed()/referenceSpeed, 0, 1)
	length := 12 + 35*speed
	start := center.Sub(dir.Mul(length * 0.35))
	end := center.Add(dir.Mul(length * 0.65))
	col := p.Ink
	if frame.Motion.Visible() {
		col = p.Red
	}
	c.FillConicalCapsule(start, end, 4.5, 2.2, col)
	tip := end.Add(dir.Mul(12))
	n := dir.Perp()
	c.FillPolygon([]Vec2{
		tip,
		end.Add(n.Mul(8)),
		end.Sub(n.Mul(8)),
	}, col)
	DrawText(c, Vec2{center.X - 14, center.Y + 58}, 1.6, "MOTION", p.Ink)
}

func drawPanelBorder(c *Canvas, p Palette) {
	w, h := float64(c.W), float64(c.H)
	bar := 7.0
	c.FillPolygon([]Vec2{{0, 0}, {w, 0}, {w, bar}, {0, bar}}, p.Ink)
	c.FillPolygon([]Vec2{{0, h - bar}, {w, h - bar}, {w, h}, {0, h}}, p.Ink)
	c.FillPolygon([]Vec2{{0, 0}, {bar, 0}, {bar, h}, {0, h}}, p.Ink)
	c.FillPolygon([]Vec2{{w - bar, 0}, {w, 0}, {w, h}, {w - bar, h}}, p.Ink)
	c.FillPolygon([]Vec2{{w - 152, h - 22}, {w - 20, h - 22}, {w - 20, h - 11}, {w - 152, h - 11}}, p.Red)
}
