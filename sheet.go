package main

var (
	colPaper      = RGB(0.035, 0.145, 0.275)
	colGridFine   = RGBA(1, 1, 1, 0.045)
	colGridCoarse = RGBA(1, 1, 1, 0.10)
	colFrame      = RGBA(1, 1, 1, 0.55)
	colText       = RGB(0.88, 0.93, 1.00)
	colTextDim    = RGB(0.55, 0.70, 0.88)
)

func drawPaper(c *Canvas, ss float64) {
	fine := 20 * ss
	coarse := 100 * ss
	w, h := float64(c.W), float64(c.H)
	for x := 0.0; x <= w; x += fine {
		c.line(x, 0, x, h, ss*0.5, colGridFine)
	}
	for y := 0.0; y <= h; y += fine {
		c.line(0, y, w, y, ss*0.5, colGridFine)
	}
	for x := 0.0; x <= w; x += coarse {
		c.line(x, 0, x, h, ss*0.8, colGridCoarse)
	}
	for y := 0.0; y <= h; y += coarse {
		c.line(0, y, w, y, ss*0.8, colGridCoarse)
	}
}

func drawFrame(c *Canvas, title, sheetNo string, ss float64) {
	m := 14 * ss
	w, h := float64(c.W), float64(c.H)
	lw := 1.6 * ss
	c.line(m, m, w-m, m, lw, colFrame)
	c.line(w-m, m, w-m, h-m, lw, colFrame)
	c.line(w-m, h-m, m, h-m, lw, colFrame)
	c.line(m, h-m, m, m, lw, colFrame)
	drawText(c, m+14*ss, m+10*ss, title, 2.4*ss, colText)
	bw, bh := 330*ss, 58*ss
	bx, by := w-m-bw, h-m-bh
	c.rect(bx, by, bx+bw, by+bh, RGBA(colPaper.R, colPaper.G, colPaper.B, 0.94))
	c.line(bx, by, bx+bw, by, ss, colFrame)
	c.line(bx, by+bh, bx+bw, by+bh, ss, colFrame)
	c.line(bx, by, bx, by+bh, ss, colFrame)
	c.line(bx+bw, by, bx+bw, by+bh, ss, colFrame)
	c.line(bx, by+bh/2, bx+bw, by+bh/2, ss*0.7, colFrame)
	drawText(c, bx+10*ss, by+8*ss, "MECH ASSEMBLY - BLUEPRINT", 1.4*ss, colTextDim)
	drawText(c, bx+10*ss, by+bh/2+8*ss, "SCALE NTS", 1.4*ss, colTextDim)
	drawText(c, bx+120*ss, by+bh/2+8*ss, "DATE 2026-11-29", 1.4*ss, colTextDim)
	drawText(c, bx+282*ss, by+bh/2+8*ss, sheetNo, 1.4*ss, colText)
}

func renderLegend(parts []*Part, w, h int, ss float64) *Canvas {
	c := NewCanvas(w, h, colPaper)
	drawPaper(c, ss)
	x := 60 * ss
	y := 110 * ss
	drawText(c, x, y, "LINE CLASSES", 2*ss, colText)
	y += 34 * ss
	swatch := func(col Color, width float64, pat []float64, label string) {
		if pat != nil {
			c.dashLine(x, y, x+120*ss, y, width, col, pat)
		} else {
			c.line(x, y, x+120*ss, y, width, col)
		}
		drawText(c, x+140*ss, y-7*ss, label, 1.8*ss, colText)
		y += 34 * ss
	}
	swatch(colPrimary, 3.0*ss, nil, "PRIMARY OUTLINE")
	swatch(colSecondary, 1.6*ss, nil, "SECONDARY EDGE")
	swatch(colHidden, 1.2*ss, []float64{7 * ss, 5 * ss}, "HIDDEN EDGE")
	swatch(colCenter, 1.0*ss, []float64{16 * ss, 5 * ss, 3 * ss, 5 * ss}, "CENTER LINE")
	swatch(colGridCoarse, 0.8*ss, nil, "PAPER GRID")
	y += 20 * ss
	drawText(c, x, y, "DEPTH SHADE", 2*ss, colText)
	y += 30 * ss
	for i := 0; i < 6; i++ {
		v := 1.0 - 0.26*float64(i)/5
		c.rect(x+float64(i)*44*ss, y, x+float64(i+1)*44*ss-6*ss, y+22*ss,
			colPrimary.Scale(v))
	}
	drawText(c, x, y+30*ss, "NEAR", 1.4*ss, colTextDim)
	drawText(c, x+214*ss, y+30*ss, "FAR", 1.4*ss, colTextDim)
	y += 70 * ss
	drawText(c, x, y, "PARTS LIST", 2*ss, colText)
	y += 32 * ss
	seen := map[string]bool{}
	for _, p := range parts {
		if p.Tag == "" || seen[p.Tag] {
			continue
		}
		seen[p.Tag] = true
		drawText(c, x, y, p.Tag+"  "+p.Name, 1.8*ss, colText)
		y += 28 * ss
	}
	y += 16 * ss
	drawText(c, x, y, "EXPLODE AXIS: +Z", 1.8*ss, colTextDim)
	y += 26 * ss
	drawText(c, x, y, "PROJECTION: ORTHOGRAPHIC", 1.8*ss, colTextDim)
	return c
}
