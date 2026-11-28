package main

import "math"

type Vec2 struct {
	X, Y float64
}

func compositePixel(p *RGBD, x, y int, c RGB, alpha, depth float64) {
	if x < 0 || x >= p.W || y < 0 || y >= p.H || alpha <= 0 {
		return
	}
	i := p.index(x, y)
	p.Pixels[i] = mixColor(p.Pixels[i], c, clamp(alpha, 0, 1))
	if alpha >= 0.45 {
		p.Depth[i] = depth
	}
}

func fillPolygon(p *RGBD, pts []Vec2, depth float64, shade func(x, y int) RGB) {
	if len(pts) < 3 {
		return
	}
	minX, maxX := pts[0].X, pts[0].X
	minY, maxY := pts[0].Y, pts[0].Y
	for _, q := range pts[1:] {
		minX = math.Min(minX, q.X)
		maxX = math.Max(maxX, q.X)
		minY = math.Min(minY, q.Y)
		maxY = math.Max(maxY, q.Y)
	}
	x0, x1 := int(math.Floor(minX))-1, int(math.Ceil(maxX))+1
	y0, y1 := int(math.Floor(minY))-1, int(math.Ceil(maxY))+1
	offsets := [4][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			inside := 0
			for _, o := range offsets {
				if pointInPolygon(float64(x)+o[0], float64(y)+o[1], pts) {
					inside++
				}
			}
			if inside > 0 {
				compositePixel(p, x, y, shade(x, y), float64(inside)/4, depth)
			}
		}
	}
}

func pointInPolygon(x, y float64, pts []Vec2) bool {
	inside := false
	j := len(pts) - 1
	for i := range pts {
		pi, pj := pts[i], pts[j]
		if (pi.Y > y) != (pj.Y > y) &&
			x < (pj.X-pi.X)*(y-pi.Y)/(pj.Y-pi.Y)+pi.X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func fillEllipse(p *RGBD, cx, cy, rx, ry, depth float64, shade func(x, y int, nx, ny float64) RGB) {
	x0, x1 := int(cx-rx-2), int(cx+rx+2)
	y0, y1 := int(cy-ry-2), int(cy+ry+2)
	offsets := [4][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			inside := 0
			for _, o := range offsets {
				nx := (float64(x) + o[0] - cx) / rx
				ny := (float64(y) + o[1] - cy) / ry
				if nx*nx+ny*ny <= 1 {
					inside++
				}
			}
			if inside > 0 {
				nx := (float64(x) + 0.5 - cx) / rx
				ny := (float64(y) + 0.5 - cy) / ry
				compositePixel(p, x, y, shade(x, y, nx, ny), float64(inside)/4, depth)
			}
		}
	}
}

func drawMidground(p *RGBD) {
	// A line of shore pines plus two islands gives the middle distance
	// enough texture to expose sub-pixel parallax without moving the horizon.
	for i := 0; i < 34; i++ {
		x := 42 + float64(i)*47 + (hashInt(i, 2)-0.5)*33
		base := p.HorizonY + 47 + 7*hashInt(i, 3)
		h := 11 + 22*hashInt(i, 4)
		w := h * (0.30 + 0.08*hashInt(i, 5))
		depth := 210 + 370*hashInt(i, 6)
		drawPine(p, x, base, h, w, depth, 0.72)
	}

	// Small distant sailboat on the lake.
	bx := float64(p.W) * 0.59
	by := p.HorizonY + 31
	fillPolygon(p, []Vec2{{bx - 9, by}, {bx + 10, by}, {bx + 6, by + 4}, {bx - 7, by + 4}}, 520,
		func(x, y int) RGB { return RGB{55, 45, 39} })
	fillPolygon(p, []Vec2{{bx - 1, by - 26}, {bx - 1, by - 1}, {bx + 9, by - 3}}, 520,
		func(x, y int) RGB { return RGB{232, 220, 194} })

	// Reeds on the near shore, still far enough to stay behind the cabin.
	for i := 0; i < 18; i++ {
		x := float64(p.W)*0.70 + float64(i)*2.7
		y0 := p.HorizonY + 67 + 8*hashInt(i, 21)
		h := 8 + 15*hashInt(i, 22)
		for y := int(y0 - h); y < int(y0); y++ {
			if hashInt(int(x*3), y*2) > 0.48 {
				compositePixel(p, int(x), y, RGB{70, 79, 48}, 0.85, 240)
			}
		}
	}
}

func drawForeground(p *RGBD) {
	// Sorted far to near. The first two pines use different depths so their
	// contours move by visibly different amounts against the far ridge.
	drawCabin(p, float64(p.W)*0.363, float64(p.H)*0.755, 178, 148, 42)
	drawPine(p, float64(p.W)*0.790, float64(p.H)*0.780, 248, 68, 28, 1.0)
	drawPine(p, float64(p.W)*0.430, float64(p.H)*0.835, 286, 82, 18.0, 1.0)
	drawPine(p, float64(p.W)*0.660, float64(p.H)*0.855, 320, 92, 12.5, 1.0)
	drawPine(p, float64(p.W)*0.152, float64(p.H)*0.895, 382, 112, 8.8, 1.0)
	drawBoulder(p, float64(p.W)*0.472, float64(p.H)*0.938, 94, 50, 6.8)
	drawFence(p)
}

func drawPine(p *RGBD, cx, baseY, height, width, depth, density float64) {
	top := baseY - height
	canopyBottom := baseY - height*0.12
	canopyH := canopyBottom - top
	x0, x1 := int(cx-width*0.62)-2, int(cx+width*0.62)+2
	y0, y1 := int(top)-2, int(baseY)+2

	for y := y0; y <= y1; y++ {
		fy := float64(y) + 0.5
		for x := x0; x <= x1; x++ {
			fx := float64(x) + 0.5
			dx := fx - cx

			// Trunk.
			trunkHalf := width * 0.035
			if fy >= canopyBottom-3 && fy <= baseY && math.Abs(dx) <= trunkHalf {
				n := fbm2(fx*0.11, fy*0.055, 3)
				c := mixColor(RGB{68, 47, 31}, RGB{38, 29, 24}, n)
				compositePixel(p, x, y, c, density, depth)
				continue
			}

			if fy < top || fy > canopyBottom {
				continue
			}
			yn := (fy - top) / canopyH
			half := width * 0.56 * math.Pow(yn, 0.68)
			scallop := 1 + 0.075*math.Sin(yn*47+math.Mod(cx, 5)) +
				0.035*math.Sin(yn*109+1.7)
			half *= scallop
			edge := math.Abs(dx) - half
			if edge > 1 {
				continue
			}
			alpha := density * (1 - smoothstep(-0.5, 1.0, edge))
			n := fbm2(fx*0.048+3.1, fy*0.031, 4)
			needle := valueNoise2(fx*0.16, fy*0.32)
			c := mixColor(RGB{20, 48, 37}, RGB{35, 70, 45}, n)
			// Sun is to the right in this panorama.
			lightSide := clamp(dx/width*1.6+0.45, 0, 1)
			c = addColor(c, RGB{76, 87, 45}, lightSide*0.22)
			if needle > 0.73 {
				c = addColor(c, RGB{35, 58, 31}, (needle-0.73)*0.65)
			}
			compositePixel(p, x, y, c, alpha, depth)
		}
	}
}

func drawBoulder(p *RGBD, cx, cy, rx, ry, depth float64) {
	fillEllipse(p, cx, cy, rx, ry, depth, func(x, y int, nx, ny float64) RGB {
		n := fbm2(float64(x)*0.055, float64(y)*0.07, 4)
		edge := math.Sqrt(nx*nx + ny*ny)
		if edge > 0.78 && n > 0.55 {
			return RGB{58, 72, 45}
		}
		c := mixColor(RGB{71, 76, 75}, RGB{116, 115, 103}, smoothstep(-0.1, 0.85, ny))
		c = addColor(c, RGB{56, 49, 31}, (n-0.5)*0.38)
		if nx > 0.25 && ny < 0.25 {
			c = addColor(c, RGB{112, 86, 53}, 0.16)
		}
		return c
	})
}

func drawFence(p *RGBD) {
	baseY := float64(p.H) * 0.895
	for i := 0; i < 7; i++ {
		x := float64(p.W)*0.505 + float64(i)*float64(p.W)*0.050
		depth := 30 - float64(i)*2.8
		h := 62 + 15*(1-float64(i)/7)
		drawPost(p, x, baseY+float64(i)*4, h, depth)
	}
}

func drawPost(p *RGBD, cx, baseY, height, depth float64) {
	half := 3.1
	x0, x1 := int(cx-half-1), int(cx+half+1)
	y0, y1 := int(baseY-height)-1, int(baseY)+1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := math.Abs(float64(x) + 0.5 - cx)
			if dx > half {
				continue
			}
			n := fbm2(float64(x)*0.13, float64(y)*0.08, 3)
			c := addColor(RGB{86, 62, 39}, RGB{26, 20, 14}, (n-0.5)*0.4)
			compositePixel(p, x, y, c, 1-smoothstep(half-1, half, dx), depth)
		}
	}
}
