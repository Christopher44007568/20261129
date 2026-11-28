package main

import (
	"image/color"
	"math"
)

func (f Figure) Draw(c *Canvas, p Palette) {
	c.FillEllipse(Vec2{f.Hip.X + 8, f.BootGroundY() + 3}, Vec2{182, 22}, 0,
		color.RGBA{35, 34, 36, 95})
	f.drawScarf(c, p)
	for _, l := range f.Limbs {
		if l.Back {
			f.drawLimb(c, l, p.InkSoft)
		}
	}
	f.drawTorso(c, p)
	for _, l := range f.Limbs {
		if !l.Back {
			f.drawLimb(c, l, p.Ink)
		}
	}
	for _, b := range f.Boots {
		f.drawBoot(c, b, p)
	}
	for i, fist := range f.Fists {
		f.drawFist(c, fist, i, p)
	}
	f.drawHead(c, p)
}

func (f Figure) BootGroundY() float64 {
	y := f.Hip.Y + 130
	for _, b := range f.Boots {
		y = math.Max(y, math.Max(b.A.Y, b.B.Y)+b.RB*0.55)
	}
	return y
}

func (f Figure) drawScarf(c *Canvas, p Palette) {
	for _, ribbon := range f.Scarf {
		edge := make([]float64, len(ribbon.Widths))
		for i, w := range ribbon.Widths {
			edge[i] = w + 5
		}
		c.FillTaperedPolyline(ribbon.Points, edge, p.Ink)
		c.FillTaperedPolyline(ribbon.Points, ribbon.Widths, p.Red)
		h := make([]Vec2, 0, len(ribbon.Points)-1)
		hw := make([]float64, 0, len(ribbon.Widths)-1)
		for i := 1; i < len(ribbon.Points); i++ {
			h = append(h, ribbon.Points[i].Add(Vec2{0, -ribbon.Widths[i] * 0.2}))
			hw = append(hw, math.Max(1.2, ribbon.Widths[i]*0.19))
		}
		if len(h) > 1 {
			c.FillTaperedPolyline(h, hw, p.Paper)
		}
	}
}

func (f Figure) drawLimb(c *Canvas, l Limb, col color.RGBA) {
	c.FillConicalCapsule(l.A, l.B, l.RA, l.RB, col)
	c.FillCircle(l.A, l.RA*0.96, col)
	c.FillCircle(l.B, l.RB*0.96, col)
	dir := l.B.Sub(l.A).Normalized()
	n := dir.Perp()
	hlA := l.A.Add(n.Mul(l.RA * 0.24))
	hlB := l.B.Add(n.Mul(l.RB * 0.24))
	c.FillConicalCapsule(hlA, hlB, l.RA*0.11, l.RB*0.08,
		color.RGBA{224, 219, 202, 95})
	if l.RA > 19 {
		band := l.A.Add(dir.Mul(14))
		c.FillConicalCapsule(band.Sub(dir.Mul(5)), band.Add(dir.Mul(5)),
			l.RA*0.65, l.RA*0.65, color.RGBA{194, 55, 48, 185})
	}
}

func (f Figure) drawTorso(c *Canvas, p Palette) {
	c.FillConicalCapsule(f.TorsoA, f.TorsoB, f.TorsoRA, f.TorsoRB, p.Ink)
	c.FillCircle(f.TorsoB, f.TorsoRB*0.96, p.Ink)
	c.FillCircle(f.TorsoA, f.TorsoRA*0.96, p.Ink)

	dir := f.TorsoB.Sub(f.TorsoA).Normalized()
	n := dir.Perp()
	waist := f.TorsoA.Add(dir.Mul(35))
	chest := f.TorsoB.Add(dir.Mul(-8))
	panel := []Vec2{
		chest.Add(n.Mul(-48)).Add(dir.Mul(7)),
		chest.Add(n.Mul(19)),
		waist.Add(n.Mul(28)),
		waist.Add(n.Mul(-28)),
	}
	c.FillPolygon(panel, p.RedDark)
	c.FillPolygon([]Vec2{
		chest.Add(n.Mul(3)).Add(dir.Mul(4)),
		chest.Add(n.Mul(20)),
		waist.Add(n.Mul(28)),
		waist.Add(n.Mul(10)),
	}, color.RGBA{p.Red.R, p.Red.G, p.Red.B, 180})
	c.FillConicalCapsule(waist.Add(n.Mul(-34)), waist.Add(n.Mul(34)),
		9, 9, p.Gold)
	c.FillConicalCapsule(waist.Add(dir.Mul(3)).Add(n.Mul(-30)),
		chest.Add(n.Mul(2)), 3, 3, color.RGBA{226, 219, 192, 110})
	c.FillCircle(f.TorsoB.Add(n.Mul(-33)).Add(dir.Mul(-17)), 30, p.Ink)
	c.FillCircle(f.TorsoB.Add(n.Mul(33)).Add(dir.Mul(-17)), 29, p.Ink)
	c.FillConicalCapsule(
		f.TorsoB.Add(n.Mul(-58)).Add(dir.Mul(-17)),
		f.TorsoB.Add(n.Mul(-9)).Add(dir.Mul(-17)),
		7, 7, p.Gold,
	)
}

func (f Figure) drawBoot(c *Canvas, b Limb, p Palette) {
	c.FillConicalCapsule(b.A, b.B, b.RA, b.RB, p.Ink)
	dir := b.B.Sub(b.A).Normalized()
	n := dir.Perp()
	soleA := b.A.Add(n.Mul(b.RA * 0.65))
	soleB := b.B.Add(n.Mul(b.RB * 0.65))
	c.FillConicalCapsule(soleA, soleB, b.RA*0.22, b.RB*0.22,
		color.RGBA{p.RedDark.R, p.RedDark.G, p.RedDark.B, 230})
	ankle := b.A.Sub(dir.Mul(4))
	c.FillConicalCapsule(ankle.Add(n.Mul(-b.RA*0.55)),
		ankle.Add(n.Mul(b.RA*0.55)), 5, 5, p.Gold)
}

func (f Figure) drawFist(c *Canvas, pos Vec2, index int, p Palette) {
	col := p.Ink
	if index%2 == 0 && f.Phase == PhaseStop {
		col = p.InkSoft
	}
	c.FillCircle(pos, 22, col)
	c.FillCircle(pos, 14, color.RGBA{62, 61, 67, 255})
	dir := Vec2{1, 0}
	if f.Facing < 0 {
		dir.X = -1
	}
	for i := -1; i <= 1; i++ {
		a := pos.Add(Vec2{-dir.X * 7, float64(i) * 7})
		b := pos.Add(Vec2{dir.X * 5, float64(i) * 6})
		c.FillConicalCapsule(a, b, 2.2, 1.6, p.InkWash)
	}
	cuff := pos.Sub(dir.Mul(17))
	c.FillConicalCapsule(cuff.Add(dir.Perp().Mul(-15)),
		cuff.Add(dir.Perp().Mul(15)), 5, 5, p.Gold)
}

func (f Figure) headPoint(x, y float64) Vec2 {
	x *= f.Facing
	s, c := math.Sin(f.HeadAngle), math.Cos(f.HeadAngle)
	return f.Head.Add(Vec2{x*c - y*s, x*s + y*c})
}

func (f Figure) drawHead(c *Canvas, p Palette) {
	hairR := Vec2{f.HeadR.X + 10, f.HeadR.Y + 10}
	c.FillEllipse(f.Head, hairR, f.HeadAngle, p.Ink)
	c.FillCircle(f.headPoint(-f.HeadR.X*0.82, 2), 17, p.Ink)
	c.FillEllipse(f.Face.C, f.Face.R, f.Face.Rotate, p.Skin)
	c.FillEllipse(
		f.Face.C.Add(Vec2{f.Face.R.X * 0.2, f.Face.R.Y * 0.35}),
		Vec2{f.Face.R.X * 0.56, f.Face.R.Y * 0.42},
		f.Face.Rotate, color.RGBA{p.SkinShade.R, p.SkinShade.G, p.SkinShade.B, 45},
	)

	hairCap := []Vec2{
		f.headPoint(-63, -7), f.headPoint(-60, -35),
		f.headPoint(-43, -59), f.headPoint(-13, -70),
		f.headPoint(22, -68), f.headPoint(52, -51),
		f.headPoint(65, -24), f.headPoint(63, -3),
		f.headPoint(48, 1), f.headPoint(38, -18),
		f.headPoint(26, -32), f.headPoint(12, -18),
		f.headPoint(1, -36), f.headPoint(-14, -21),
		f.headPoint(-31, -39), f.headPoint(-47, -17),
	}
	c.FillPolygon(hairCap, p.Ink)
	for i := 0; i < 4; i++ {
		x0 := -54 + float64(i)*20
		c.FillPolygon([]Vec2{
			f.headPoint(x0, -47+float64(i%2)*7),
			f.headPoint(x0-16, -72),
			f.headPoint(x0+5, -63),
		}, p.Ink)
	}
	c.FillEllipse(f.headPoint(-49, 3), Vec2{11, 17}, f.HeadAngle,
		p.SkinShade)
	c.FillConicalCapsule(f.headPoint(-51, -6), f.headPoint(-47, 11),
		2.2, 2.2, p.Ink)

	eyeA := f.headPoint(6, -9)
	eyeB := f.headPoint(38, -5)
	c.FillConicalCapsule(eyeA, eyeB, 6, 4.5, p.Ink)
	c.FillConicalCapsule(f.headPoint(12, -10), f.headPoint(34, -7),
		2.8, 2.2, p.Red)
	c.FillCircle(f.headPoint(25, -8), 2.2, p.Paper)
	c.FillConicalCapsule(f.headPoint(3, -28), f.headPoint(40, -22),
		3.6, 2.6, p.Ink)
	c.FillConicalCapsule(f.headPoint(41, 5), f.headPoint(51, 14),
		2.6, 1.2, p.Ink)
	c.FillConicalCapsule(f.headPoint(25, 30), f.headPoint(43, 26),
		2.5, 2.0, p.Ink)
	c.FillConicalCapsule(f.headPoint(50, 14), f.headPoint(55, 15),
		1.5, 1.0, p.Ink)
	c.FillConicalCapsule(f.headPoint(53, 14), f.headPoint(56, 11),
		1.2, 0.8, p.Ink)
}
