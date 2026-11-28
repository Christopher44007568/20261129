package main

import "math"

func fillRect(p *RGBD, x0, y0, x1, y1, depth float64, shade func(x, y int) RGB) {
	pts := []Vec2{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	fillPolygon(p, pts, depth, shade)
}

func drawLine(p *RGBD, x0, y0, x1, y1, radius, depth float64, c RGB, alpha float64) {
	minX := int(math.Floor(math.Min(x0, x1)-radius)) - 1
	maxX := int(math.Ceil(math.Max(x0, x1)+radius)) + 1
	minY := int(math.Floor(math.Min(y0, y1)-radius)) - 1
	maxY := int(math.Ceil(math.Max(y0, y1)+radius)) + 1
	dx, dy := x1-x0, y1-y0
	den := dx*dx + dy*dy
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			t := 0.0
			if den > 0 {
				t = clamp(((px-x0)*dx+(py-y0)*dy)/den, 0, 1)
			}
			qx, qy := x0+t*dx, y0+t*dy
			dist := math.Hypot(px-qx, py-qy)
			if dist <= radius+1 {
				a := alpha * (1 - smoothstep(radius-0.7, radius+0.7, dist))
				compositePixel(p, x, y, c, a, depth)
			}
		}
	}
}

func drawCabin(p *RGBD, cx, baseY, width, height, depth float64) {
	wallW := width * 0.80
	wallTop := baseY - height*0.55
	left := cx - wallW*0.5
	right := cx + wallW*0.5
	peakY := baseY - height
	eaveY := wallTop + 4

	// Chimney, then walls, then roof so the roof overlaps its base.
	fillRect(p, right-24, wallTop-34, right-6, wallTop+8, depth,
		func(x, y int) RGB {
			n := fbm2(float64(x)*0.09, float64(y)*0.11, 3)
			return addColor(RGB{94, 82, 72}, RGB{31, 25, 20}, (n-0.5)*0.35)
		})
	fillRect(p, right-27, wallTop-37, right-3, wallTop-28, depth,
		func(x, y int) RGB { return RGB{54, 50, 47} })

	fillRect(p, left, wallTop, right, baseY, depth,
		func(x, y int) RGB {
			n := fbm2(float64(x)*0.037, float64(y)*0.16, 4)
			c := mixColor(RGB{122, 77, 46}, RGB{83, 54, 38}, n)
			if int(float64(y)-wallTop)%13 < 2 {
				c = addColor(c, RGB{38, 27, 19}, 0.52)
			}
			return c
		})

	fillRect(p, left-5, baseY-15, right+5, baseY+4, depth,
		func(x, y int) RGB {
			n := fbm2(float64(x)*0.13, float64(y)*0.2, 3)
			return addColor(RGB{79, 76, 67}, RGB{24, 22, 18}, n*0.34)
		})

	roof := []Vec2{
		{left - width*0.13, eaveY},
		{cx, peakY},
		{right + width*0.13, eaveY},
		{right + width*0.09, eaveY + 12},
		{cx, peakY + 12},
		{left - width*0.09, eaveY + 12},
	}
	fillPolygon(p, roof, depth, func(x, y int) RGB {
		n := fbm2(float64(x)*0.065, float64(y)*0.11, 4)
		c := mixColor(RGB{66, 47, 42}, RGB{42, 35, 35}, n)
		if n > 0.72 {
			c = addColor(c, RGB{32, 22, 18}, 0.28)
		}
		return c
	})
	drawLine(p, left-width*0.13, eaveY, cx, peakY, 1.4, depth, RGB{38, 30, 28}, 0.95)
	drawLine(p, cx, peakY, right+width*0.13, eaveY, 1.4, depth, RGB{38, 30, 28}, 0.95)

	// Door and two glowing windows. Their straight edges are useful visual
	// anchors when comparing relative parallax.
	doorW := width * 0.15
	doorH := height * 0.28
	fillRect(p, cx-doorW*0.5, baseY-doorH, cx+doorW*0.5, baseY-13, depth,
		func(x, y int) RGB {
			n := fbm2(float64(x)*0.12, float64(y)*0.13, 3)
			return mixColor(RGB{47, 34, 26}, RGB{29, 24, 21}, n)
		})
	fillRect(p, left+24, wallTop+24, left+24+width*0.15, wallTop+24+height*0.18, depth,
		func(x, y int) RGB { return RGB{235, 174, 76} })
	fillRect(p, right-24-width*0.15, wallTop+24, right-24, wallTop+24+height*0.18, depth,
		func(x, y int) RGB { return RGB{226, 158, 63} })
	drawLine(p, left+24+width*0.075, wallTop+24, left+24+width*0.075,
		wallTop+24+height*0.18, 1.2, depth, RGB{62, 44, 30}, 1)
	drawLine(p, right-24-width*0.075, wallTop+24, right-24-width*0.075,
		wallTop+24+height*0.18, 1.2, depth, RGB{62, 44, 30}, 1)
	drawLine(p, left+24, wallTop+24+height*0.09, left+24+width*0.15,
		wallTop+24+height*0.09, 1.2, depth, RGB{62, 44, 30}, 1)
	drawLine(p, right-24-width*0.15, wallTop+24+height*0.09, right-24,
		wallTop+24+height*0.09, 1.2, depth, RGB{62, 44, 30}, 1)
}
