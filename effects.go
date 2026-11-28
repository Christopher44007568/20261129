package main

import (
	"image/color"
	"math"
	"math/rand"
)

func drawDashFX(c *Canvas, frame Frame, p Palette) {
	tail := frame.Figure.Boots[0].B
	rng := rand.New(rand.NewSource(90210))
	for i := 0; i < 8; i++ {
		x := tail.X - 25 - rng.Float64()*140
		y := tail.Y + 5 + rng.Float64()*25
		rx := 13 + rng.Float64()*28
		ry := 5 + rng.Float64()*9
		c.FillEllipse(Vec2{x, y}, Vec2{rx, ry}, -0.12,
			color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 22})
		c.FillEllipse(Vec2{x + 3, y - 2}, Vec2{rx * 0.7, ry * 0.65}, -0.12,
			color.RGBA{p.Paper.R, p.Paper.G, p.Paper.B, 95})
	}
	for i := 0; i < 5; i++ {
		y := tail.Y - 30 + float64(i)*13
		c.FillConicalCapsule(
			Vec2{tail.X - 138 - float64(i)*15, y},
			Vec2{tail.X - 55 - float64(i)*4, y + 2},
			1.0, 3.2, color.RGBA{p.RedDark.R, p.RedDark.G, p.RedDark.B, 115},
		)
	}
}

func drawStopFX(c *Canvas, frame Frame, p Palette) {
	for _, boot := range frame.Figure.Boots {
		contact := boot.B
		rng := rand.New(rand.NewSource(int64(contact.X * 31)))
		for i := 0; i < 7; i++ {
			a := -math.Pi*0.94 + float64(i)/6*math.Pi*0.88
			l := 11 + rng.Float64()*28
			a0 := contact.Add(Vec2{math.Cos(a) * 9, math.Sin(a) * 5})
			a1 := contact.Add(Vec2{math.Cos(a) * l, math.Sin(a) * l * 0.48})
			col := p.Ink
			if i%3 == 0 {
				col = p.Red
			}
			col.A = 150
			c.FillConicalCapsule(a0, a1, 2.2, 0.5, col)
		}
		for i := 0; i < 4; i++ {
			x := contact.X - 10 + (rng.Float64()*2-1)*36
			y := contact.Y + 2 + rng.Float64()*18
			c.FillEllipse(Vec2{x, y}, Vec2{20 + rng.Float64()*24, 6 + rng.Float64()*8},
				-0.12, color.RGBA{p.Ink.R, p.Ink.G, p.Ink.B, 18})
		}
	}
	drawArc(c, frame.Figure.Boots[1].B, 48, -2.85, -0.15, 3.0,
		color.RGBA{p.Gold.R, p.Gold.G, p.Gold.B, 190})
	drawArc(c, frame.Figure.Boots[1].B, 60, -2.5, -0.65, 1.5,
		color.RGBA{p.Red.R, p.Red.G, p.Red.B, 145})
}
