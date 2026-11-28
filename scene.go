package main

import "math"

const (
	skyDepth      = 1.0e8
	farDepth      = 4.5e4
	midDepth      = 8.0e3
	forestDepth   = 7.0e2
	groundDepth   = 1.4e3
	waterDepth    = 2.2e3
	panoramaHFOV  = 160.0 * math.Pi / 180.0
	horizonFactor = 0.54
)

func BuildScene(w, h int) *RGBD {
	p := NewRGBD(w, h, panoramaHFOV, float64(h)*horizonFactor)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c, d := backgroundAt(p, x, y)
			p.Set(x, y, c, d)
		}
	}
	drawMidground(p)
	drawForeground(p)
	return p
}

func backgroundAt(p *RGBD, x, y int) (RGB, float64) {
	lon, _ := p.LonLatAt(x, y)
	lonDeg := lon * 180 / math.Pi
	horizon := p.HorizonY
	h := float64(p.H)

	if float64(y) < horizon-1 {
		// Layered ridges are painted from far to near. Their depth is large,
		// so a small camera translation changes them by a fraction of a pixel.
		if top := farRidgeTop(h, lonDeg); float64(y) >= top {
			return farMountainAt(p, x, y, top, lonDeg), farDepth
		}
		if top := midRidgeTop(h, lonDeg); float64(y) >= top {
			return midMountainAt(x, y, top, lonDeg), midDepth
		}
		if top := treeLineTop(horizon, lonDeg); float64(y) >= top {
			return treeLineAt(x, y, top, lonDeg), forestDepth
		}
		return skyAt(p, x, y, lonDeg), skyDepth
	}

	shore := horizon + 44 + 7*math.Sin(lonDeg*0.075) + 3*math.Sin(lonDeg*0.29)
	if float64(y) < shore {
		return waterAt(p, x, y, lonDeg), waterDepth
	}
	return meadowAt(p, x, y, lonDeg), groundDepth
}

func skyAt(p *RGBD, x, y int, lonDeg float64) RGB {
	horizon := p.HorizonY
	t := float64(y) / horizon
	top := RGB{25, 45, 82}
	upper := RGB{53, 101, 145}
	haze := RGB{239, 186, 137}
	c := mixColor(top, upper, smoothstep(0.02, 0.72, t))
	c = mixColor(c, haze, smoothstep(0.62, 0.99, t))

	// Two soft cloud decks, seeded in panorama coordinates so they remain
	// stable while the camera moves.
	n1 := fbm2(lonDeg*0.052+3.2, float64(y)*0.012+1.7, 5)
	n2 := fbm2(lonDeg*0.095-8.1, float64(y)*0.020+5.3, 4)
	deck := smoothstep(0.54, 0.72, n1) * (1 - smoothstep(0.78, 0.96, t))
	wisp := smoothstep(0.64, 0.78, n2) * smoothstep(0.08, 0.30, t) * (1 - smoothstep(0.68, 0.88, t))
	cloud := clamp(0.72*deck+0.33*wisp, 0, 0.78)
	c = mixColor(c, RGB{248, 221, 211}, cloud)

	sx, sy := p.PixelAtLonLat(31*math.Pi/180, 18.5*math.Pi/180)
	dx, dy := (float64(x)-sx)/118, (float64(y)-sy)/118
	dist2 := dx*dx + dy*dy
	glow := math.Exp(-dist2*1.7)*0.52 + math.Exp(-dist2*7.0)*0.35
	c = addColor(c, RGB{255, 180, 83}, glow)
	if dist2 < 1 {
		c = mixColor(c, RGB{255, 246, 210}, smoothstep(1, 0.58, dist2))
	}

	// A few distant birds, intentionally at sky depth.
	birdSeed := hashInt(x/97, 17)
	if birdSeed > 0.993 && float64(y) > float64(p.H)*0.16 && float64(y) < float64(p.H)*0.38 {
		phase := math.Mod(float64(x)+float64(y)*0.7, 19)
		if phase < 2 || (phase > 4 && phase < 6) {
			c = mixColor(c, RGB{34, 45, 64}, 0.70)
		}
	}
	return c
}

func farRidgeTop(h, lonDeg float64) float64 {
	peak := math.Abs(math.Sin(lonDeg*0.071 + 0.9))
	peak = math.Pow(peak, 1.45)
	ridge := 0.16 + 0.065*math.Sin(lonDeg*0.19+2.4) +
		0.027*math.Sin(lonDeg*0.53+5.0) + 0.050*peak
	ridge += 0.035 * fbm1(lonDeg*0.085+12.0, 5)
	return h*horizonFactor - h*ridge
}

func farMountainAt(p *RGBD, x, y int, top, lonDeg float64) RGB {
	depthFromTop := float64(y) - top
	shade := smoothstep(0, float64(p.H)*0.22, depthFromTop)
	c := mixColor(RGB{113, 132, 157}, RGB{54, 72, 104}, shade)
	texture := fbm2(lonDeg*0.27, float64(y)*0.055, 5)
	c = addColor(c, RGB{28, 24, 18}, (texture-0.5)*0.28)

	snowNoise := fbm2(lonDeg*0.36+5.0, float64(y)*0.13, 3)
	snowLine := smoothstep(0, 74, 74-depthFromTop) * smoothstep(0.38, 0.72, snowNoise)
	snowLine *= smoothstep(0.27, 0.42, (p.HorizonY-top)/float64(p.H))
	c = mixColor(c, RGB{224, 230, 230}, snowLine*0.85)

	// Warm rim light from the sun side.
	light := clamp(math.Sin(lonDeg*0.043+0.4), 0, 1) * smoothstep(90, 0, depthFromTop)
	return addColor(c, RGB{117, 74, 40}, light*0.16)
}

func midRidgeTop(h, lonDeg float64) float64 {
	ridge := 0.050 + 0.022*math.Sin(lonDeg*0.23+1.8) +
		0.012*math.Sin(lonDeg*0.67+0.2) + 0.020*fbm1(lonDeg*0.15+4.0, 4)
	return h*horizonFactor - h*ridge
}

func midMountainAt(x, y int, top float64, lonDeg float64) RGB {
	shade := smoothstep(0, 82, float64(y)-top)
	c := mixColor(RGB{63, 92, 92}, RGB{27, 55, 57}, shade)
	n := fbm2(lonDeg*0.5+2.7, float64(y)*0.09, 4)
	c = addColor(c, RGB{26, 22, 13}, (n-0.5)*0.30)
	lit := smoothstep(0.45, 0.95, n) * smoothstep(72, 0, float64(y)-top)
	return addColor(c, RGB{140, 93, 49}, lit*0.16)
}

func treeLineTop(horizon float64, lonDeg float64) float64 {
	n := fbm1(lonDeg*0.42+20.0, 5)
	spikes := math.Pow(math.Abs(math.Sin(lonDeg*1.73+0.5)), 0.55)
	return horizon - (10 + 23*n + 10*spikes)
}

func treeLineAt(x, y int, top float64, lonDeg float64) RGB {
	n := fbm2(lonDeg*1.2, float64(y)*0.2, 3)
	c := mixColor(RGB{28, 56, 44}, RGB{15, 35, 32}, n)
	return addColor(c, RGB{86, 107, 56}, smoothstep(0.58, 0.92, n)*0.22)
}

func waterAt(p *RGBD, x, y int, lonDeg float64) RGB {
	horizon := p.HorizonY
	d := float64(y) - horizon
	c := mixColor(RGB{111, 138, 142}, RGB{42, 82, 99}, smoothstep(0, 115, d))
	sunX := float64(p.W) * 0.69
	reflect := math.Exp(-math.Pow((float64(x)-sunX)/(float64(p.W)*0.075), 2)) * math.Exp(-d/95)
	c = addColor(c, RGB{255, 184, 88}, reflect*0.56)
	ripple := math.Sin(float64(x)*0.115+d*0.29+lonDeg*0.17) * 0.5
	ripple *= smoothstep(0, 25, d) * (1 - smoothstep(35, 65, d))
	if ripple > 0.24 {
		c = addColor(c, RGB{220, 205, 160}, ripple*0.26)
	}
	return c
}

func meadowAt(p *RGBD, x, y int, lonDeg float64) RGB {
	t := smoothstep(p.HorizonY+45, float64(p.H), float64(y))
	c := mixColor(RGB{74, 98, 67}, RGB{42, 67, 45}, t)
	n := fbm2(float64(x)*0.018, float64(y)*0.026, 5)
	c = addColor(c, RGB{74, 67, 31}, (n-0.5)*0.42)
	c = addColor(c, RGB{139, 130, 63}, smoothstep(0.58, 0.86, n)*0.18)

	// A pale footpath enters the valley near the cabin.
	pathX := float64(p.W)*0.46 + math.Sin((float64(y)-p.HorizonY)*0.012)*95
	half := 8 + 52*smoothstep(p.HorizonY+55, float64(p.H), float64(y))
	edge := math.Abs(float64(x)-pathX) - half
	if edge < 0 {
		walk := smoothstep(-edge, 4, 0)
		path := mixColor(RGB{154, 133, 99}, RGB{113, 96, 74}, t)
		path = addColor(path, RGB{40, 31, 20}, (n-0.5)*0.25)
		c = mixColor(c, path, walk)
	}
	return c
}

func addColor(c RGB, add RGB, amount float64) RGB {
	amount = clamp(amount, 0, 1)
	return RGB{
		R: uint8(clamp(float64(c.R)+float64(add.R)*amount, 0, 255)),
		G: uint8(clamp(float64(c.G)+float64(add.G)*amount, 0, 255)),
		B: uint8(clamp(float64(c.B)+float64(add.B)*amount, 0, 255)),
	}
}
