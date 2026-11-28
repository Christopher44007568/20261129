package main

import (
	"math"
	"math/rand"
)

const (
	sceneWidth  = 960
	sceneHeight = 540
)

var (
	cInk     = hex(0x080b18)
	cNight   = hex(0x101b2d)
	cNavy    = hex(0x183047)
	cDeep    = hex(0x244c59)
	cTeal    = hex(0x356f72)
	cPine    = hex(0x528f83)
	cSage    = hex(0x84b49a)
	cMint    = hex(0xc4d9b6)
	cBone    = hex(0xe9e3bc)
	cCream   = hex(0xf7d99a)
	cAmber   = hex(0xf2a65f)
	cCoral   = hex(0xe96d55)
	cCrimson = hex(0xb83f57)
	cPlum    = hex(0x6d3e5b)
	cMauve   = hex(0xa96172)
	cRose    = hex(0xd88983)
)

type polygonPart struct {
	points []point
	fill   RGB
}

func renderScene() *surface {
	s := newSurface(sceneWidth, sceneHeight)
	s.fillBackground(hex(0x07101f), hex(0x2c6570))
	renderSky(s)
	renderSkyline(s)
	renderBridges(s)
	renderPlatforms(s)
	renderCharacter(s)
	renderAtmosphere(s)
	finalizeSceneMasks(s)
	return s
}

func renderSky(s *surface) {
	// Broad atmospheric wash behind the moon.
	s.fillEllipse(748, 145, 184, 172, cTeal, 0.10, -1)
	s.fillEllipse(748, 145, 145, 138, cSage, 0.09, -1)
	s.fillCircle(748, 145, 94, cCream, 1, -1)
	s.fillCircle(733, 130, 42, cBone, 0.34, -1)
	s.fillCircle(760, 169, 61, cAmber, 0.10, -1)

	// Horizontal cloud bands cut through the disc and keep it from reading as a
	// flat UI icon in the source render.
	for _, band := range []struct {
		y, rx, ry, a float64
	}{
		{120, 214, 7, 0.12},
		{157, 250, 8, 0.18},
		{202, 214, 6, 0.12},
		{238, 176, 5, 0.10},
	} {
		s.fillEllipse(742, band.y, band.rx, band.ry, cDeep, band.a, -1)
	}

	rng := rand.New(rand.NewSource(49))
	for i := 0; i < 54; i++ {
		x := rng.Float64() * sceneWidth
		y := rng.Float64() * 290
		r := 0.7 + rng.Float64()*1.8
		a := 0.10 + rng.Float64()*0.42
		if x > 630 && y < 245 {
			continue
		}
		s.fillCircle(x, y, r, cMint, a, -1)
	}

	// A few long, very thin contrails are deliberately drawn before the
	// skyline. They are also tagged as fine structure for the sampler.
	s.strokeSegment(-30, 64, 690, 156, 1.4, cMint, 0.23, maskFine)
	s.strokeSegment(260, -20, 990, 91, 1.0, cBone, 0.18, maskFine)
}

func renderSkyline(s *surface) {
	rng := rand.New(rand.NewSource(20261129))
	// Far skyline: low contrast, broad blocks.
	for x := -30.0; x < sceneWidth+40; {
		w := 26 + rng.Float64()*54
		top := 300 + rng.Float64()*74
		s.fillRect(x, top, x+w, 438, cDeep, 0.72, -1)
		if rng.Float64() < 0.45 {
			s.fillRect(x+w*0.42, top-16-rng.Float64()*25, x+w*0.42+3, top, cDeep, 0.72, -1)
		}
		for wy := top + 14; wy < 410; wy += 18 {
			for wx := x + 8; wx < x+w-7; wx += 15 {
				if rng.Float64() < 0.23 {
					s.fillRect(wx, wy, wx+4, wy+5, cAmber, 0.34+rng.Float64()*0.28, -1)
				}
			}
		}
		x += w + 3 + rng.Float64()*12
	}

	// Near skyline is darker and has a few larger lit windows.
	for x := -20.0; x < sceneWidth+30; {
		w := 48 + rng.Float64()*92
		top := 348 + rng.Float64()*55
		s.fillRect(x, top, x+w, 444, cNight, 0.92, -1)
		s.fillRect(x+6, top-5, x+w-6, top+2, cInk, 0.68, -1)
		for wy := top + 18; wy < 422; wy += 24 {
			for wx := x + 13; wx < x+w-10; wx += 22 {
				if rng.Float64() < 0.18 {
					s.fillRect(wx, wy, wx+6, wy+8, cCream, 0.45+rng.Float64()*0.32, -1)
				}
			}
		}
		x += w + 10 + rng.Float64()*30
	}

	// Mist strips soften the transition without turning into per-pixel noise.
	s.fillEllipse(320, 398, 365, 26, cSage, 0.10, -1)
	s.fillEllipse(770, 410, 280, 20, cTeal, 0.12, -1)
	s.fillEllipse(430, 362, 230, 14, cMint, 0.045, -1)
}

func renderBridges(s *surface) {
	// Long cable decks and dangling utilities create the thin-line stress case.
	s.strokeSegment(-20, 391, 980, 374, 5, cInk, 0.62, maskFine)
	s.strokeSegment(-20, 388, 980, 371, 1.5, cMint, 0.24, maskFine)
	for x := 40.0; x < 940; x += 116 {
		top := 371 + (x/980)*17
		s.strokeSegment(x, top-55, x, top+7, 2.1, cNight, 0.85, maskFine)
		s.strokeSegment(x-9, top-55, x, top-64, 1.4, cNight, 0.85, maskFine)
		s.strokeSegment(x+9, top-55, x, top-64, 1.4, cNight, 0.85, maskFine)
	}
}

func renderPlatforms(s *surface) {
	renderLeftLedge(s)
	renderRightLedge(s)
	renderMainPlatform(s)
}

func renderLeftLedge(s *surface) {
	top := []point{{66, 345}, {227, 329}, {254, 341}, {239, 356}, {84, 357}}
	front := []point{{84, 357}, {239, 356}, {237, 378}, {204, 386}, {113, 383}, {84, 371}}
	s.fillPolygon(top, cDeep, 1, maskPlatform)
	s.fillPolygon(front, cNight, 1, maskPlatform)
	s.fillPolygon([]point{{73, 345}, {226, 329}, {253, 339}, {238, 346}, {83, 350}}, cTeal, 0.85, maskPlatform)
	s.strokeSegment(74, 345, 229, 330, 6, cMint, 1, maskEdge)
	s.strokeSegment(75, 343, 229, 328, 2, cBone, 0.86, maskEdge)

	s.strokeSegment(111, 378, 87, 429, 2.2, cNight, 0.9, maskFine)
	s.strokeSegment(196, 383, 207, 435, 2.2, cNight, 0.9, maskFine)
	s.strokeSegment(139, 383, 137, 412, 1.5, cDeep, 0.9, maskFine)
	s.fillCircle(137, 415, 3.1, cAmber, 0.8, -1)
}

func renderRightLedge(s *surface) {
	top := []point{{679, 374}, {877, 358}, {923, 372}, {906, 390}, {707, 392}}
	front := []point{{707, 392}, {906, 390}, {903, 415}, {853, 424}, {753, 421}, {708, 406}}
	s.fillPolygon(top, cTeal, 1, maskPlatform)
	s.fillPolygon(front, cNight, 1, maskPlatform)
	s.fillPolygon([]point{{687, 374}, {877, 358}, {923, 370}, {905, 380}, {708, 383}}, cDeep, 0.92, maskPlatform)
	s.strokeSegment(685, 373, 879, 359, 6, cMint, 1, maskEdge)
	s.strokeSegment(687, 371, 878, 357, 2, cBone, 0.82, maskEdge)

	for _, x := range []float64{720, 790, 872} {
		s.strokeSegment(x, 390, x-8, 446, 2.3, cNight, 0.94, maskFine)
	}
	s.strokeSegment(861, 361, 861, 294, 2.2, cInk, 0.92, maskFine)
	s.strokeSegment(843, 311, 880, 311, 1.8, cInk, 0.82, maskFine)
	s.fillCircle(861, 292, 4, cCoral, 0.9, -1)
}

func renderMainPlatform(s *surface) {
	surfacePoly := []point{{24, 446}, {762, 430}, {934, 448}, {923, 471}, {57, 471}}
	frontPoly := []point{{57, 471}, {923, 471}, {918, 499}, {794, 511}, {692, 502}, {511, 515}, {394, 503}, {275, 511}, {177, 497}, {57, 501}}
	lipPoly := []point{{24, 446}, {762, 430}, {934, 448}, {923, 456}, {761, 439}, {34, 453}}

	s.fillPolygon(surfacePoly, cDeep, 1, maskPlatform)
	s.fillPolygon(frontPoly, cNight, 1, maskPlatform)
	s.fillPolygon(lipPoly, cTeal, 0.96, maskPlatform)
	s.strokeSegment(31, 448, 765, 432, 7, cMint, 1, maskEdge)
	s.strokeSegment(34, 445, 765, 430, 2.4, cBone, 0.9, maskEdge)

	// Surface grain and seams, all kept as restrained structural detail.
	for _, seam := range []struct{ x0, y0, x1, y1 float64 }{
		{154, 450, 169, 470}, {317, 444, 337, 469}, {535, 439, 551, 469},
		{663, 436, 677, 470}, {792, 434, 809, 468}, {875, 443, 892, 469},
	} {
		s.strokeSegment(seam.x0, seam.y0, seam.x1, seam.y1, 2, cNavy, 0.75, maskPlatform)
	}
	for _, x := range []float64{109, 249, 391, 536, 702, 846} {
		s.fillRect(x, 474, x+13, 497, cNight, 1, maskPlatform)
		s.fillRect(x+3, 474, x+5, 498, cDeep, 0.68, maskPlatform)
	}
	s.strokeSegment(98, 504, 192, 524, 3, cInk, 0.8, maskFine)
	s.strokeSegment(674, 517, 762, 531, 3, cInk, 0.8, maskFine)
	s.strokeSegment(843, 504, 915, 519, 2.4, cInk, 0.8, maskFine)
}

func renderCharacter(s *surface) {
	parts := []polygonPart{
		{
			points: []point{{385, 367}, {407, 368}, {401, 407}, {393, 441}, {371, 443}, {362, 419}, {373, 395}},
			fill:   cPlum,
		},
		{
			points: []point{{413, 367}, {432, 363}, {445, 411}, {448, 440}, {427, 445}, {410, 414}},
			fill:   cPlum,
		},
		{
			points: []point{{360, 425}, {395, 421}, {397, 442}, {362, 446}, {354, 438}},
			fill:   cInk,
		},
		{
			points: []point{{418, 421}, {449, 417}, {452, 439}, {431, 446}, {414, 442}},
			fill:   cInk,
		},
		{
			points: []point{{375, 232}, {404, 222}, {432, 237}, {447, 298}, {462, 352}, {439, 383}, {407, 376}, {381, 388}, {354, 359}, {360, 297}},
			fill:   cNavy,
		},
		{
			points: []point{{393, 219}, {424, 219}, {430, 239}, {399, 245}, {389, 233}},
			fill:   cMauve,
		},
		{
			points: []point{{373, 152}, {412, 148}, {434, 161}, {440, 178}, {369, 184}, {358, 169}},
			fill:   cPlum,
		},
		{
			points: []point{{330, 179}, {446, 170}, {473, 183}, {435, 194}, {352, 199}, {324, 191}},
			fill:   cInk,
		},
	}

	for _, part := range parts {
		charOutlinePolygon(s, part.points)
	}
	for _, part := range parts {
		charFillPolygon(s, part.points, part.fill)
	}

	// Hood and visible profile. The bright face patch is what makes the head
	// readable when the coat collapses to a couple of dark pixels.
	s.fillCircle(401, 201, 31, cInk, 1, maskCharacter)
	s.fillCircle(401, 201, 31, cInk, 0, maskOutline)
	s.fillCircle(401, 201, 26, cPlum, 1, maskCharacter)
	s.fillCircle(401, 201, 26, cPlum, 0, maskCharacterFill)
	s.fillEllipse(420, 204, 12, 15, cCream, 1, maskCharacter)
	s.fillEllipse(420, 204, 12, 15, cCream, 0, maskCharacterFill)
	s.fillCircle(424, 200, 2.4, cInk, 1, maskCharacter)
	s.strokeSegment(429, 204, 435, 207, 2.2, cRose, 1, maskCharacter)
	s.strokeSegment(423, 214, 430, 215, 1.6, cCrimson, 0.9, maskCharacter)

	charOutlinePolygon(s, []point{{433, 184}, {449, 181}, {457, 189}, {443, 193}})
	charFillPolygon(s, []point{{433, 184}, {449, 181}, {457, 189}, {443, 193}}, cInk)

	renderScarf(s)

	// The arm and hand are separate capsules so their silhouette survives even
	// when the coat and background share a mid-tone.
	armOutline := []point{{429, 252}, {448, 294}, {461, 326}}
	s.strokePolyline(armOutline, 21, cInk, 1, maskCharacter)
	s.strokePolyline(armOutline, 21, cInk, 0, maskOutline)
	s.strokePolyline(armOutline, 14, cNavy, 1, maskCharacter)
	s.strokePolyline(armOutline, 14, cNavy, 0, maskCharacterFill)
	s.fillCircle(462, 329, 9, cInk, 1, maskCharacter)
	s.fillCircle(462, 329, 9, cInk, 0, maskOutline)
	s.fillCircle(462, 329, 6, cRose, 1, maskCharacter)
	s.fillCircle(462, 329, 6, cRose, 0, maskCharacterFill)

	renderStaffAndLantern(s)
}

func charOutlinePolygon(s *surface, points []point) {
	s.strokePolygon(points, 8, cInk, 1, maskCharacter)
	s.strokePolygon(points, 8, cInk, 0, maskOutline)
}

func charFillPolygon(s *surface, points []point, c RGB) {
	s.fillPolygon(points, c, 1, maskCharacter)
	s.fillPolygon(points, c, 0, maskCharacterFill)
}

func renderScarf(s *surface) {
	back := []point{{407, 240}, {377, 234}, {344, 241}, {309, 230}, {273, 241}, {241, 233}}
	backWidths := []float64{15, 14, 11, 9, 6, 3}
	taperedOutline(s, back, backWidths)
	taperedFill(s, back, backWidths, cCrimson)

	front := []point{{406, 244}, {373, 255}, {342, 250}, {307, 263}, {272, 256}, {236, 269}}
	frontWidths := []float64{19, 18, 15, 12, 8, 4}
	taperedOutline(s, front, frontWidths)
	taperedFill(s, front, frontWidths, cCoral)

	for i := 1; i < len(front)-1; i++ {
		s.fillCircle(front[i].x, front[i].y-2, frontWidths[i]*0.19, cAmber, 0.55, maskCharacter)
	}
	s.fillEllipse(404, 238, 22, 14, cCrimson, 0.9, maskCharacter)
}

func taperedOutline(s *surface, points []point, widths []float64) {
	for i := 0; i+1 < len(points); i++ {
		w := (widths[i] + widths[i+1]) * 0.5
		s.strokeSegment(points[i].x, points[i].y, points[i+1].x, points[i+1].y, w+8, cInk, 1, maskCharacter)
		s.strokeSegment(points[i].x, points[i].y, points[i+1].x, points[i+1].y, w+8, cInk, 0, maskOutline)
	}
	for i, p := range points {
		s.fillCircle(p.x, p.y, (widths[i]+8)*0.5, cInk, 1, maskCharacter)
		s.fillCircle(p.x, p.y, (widths[i]+8)*0.5, cInk, 0, maskOutline)
	}
}

func taperedFill(s *surface, points []point, widths []float64, c RGB) {
	for i := 0; i+1 < len(points); i++ {
		w := (widths[i] + widths[i+1]) * 0.5
		s.strokeSegment(points[i].x, points[i].y, points[i+1].x, points[i+1].y, w, c, 1, maskCharacter)
		s.strokeSegment(points[i].x, points[i].y, points[i+1].x, points[i+1].y, w, c, 0, maskCharacterFill)
	}
	for i, p := range points {
		s.fillCircle(p.x, p.y, widths[i]*0.5, c, 1, maskCharacter)
		s.fillCircle(p.x, p.y, widths[i]*0.5, c, 0, maskCharacterFill)
	}
}

func renderStaffAndLantern(s *surface) {
	s.strokeSegment(470, 250, 470, 439, 6, cInk, 0.88, -1)
	s.strokeSegment(470, 252, 470, 439, 2.2, cBone, 0.92, maskHighlight)
	s.strokeSegment(470, 316, 486, 337, 2.2, cInk, 0.9, maskHighlight)

	s.fillCircle(493, 355, 35, cAmber, 0.065, -1)
	s.fillCircle(493, 355, 23, cAmber, 0.11, -1)
	s.fillRect(479, 340, 507, 369, cInk, 0.9, -1)
	s.fillEllipse(493, 354, 11, 14, cAmber, 1, maskHighlight)
	s.fillEllipse(493, 354, 7, 10, cCream, 0.86, maskHighlight)
	s.fillRect(479, 337, 507, 342, cInk, 1, -1)
	s.fillRect(479, 368, 507, 372, cInk, 1, -1)
	s.strokeSegment(486, 328, 500, 328, 1.8, cInk, 0.86, maskHighlight)
}

func renderAtmosphere(s *surface) {
	// Translucent fog is intentionally multi-scale: broad gradients survive
	// downsampling, while individual droplets are allowed to average away.
	s.fillEllipse(250, 466, 390, 23, cMint, 0.035, -1)
	s.fillEllipse(720, 486, 360, 18, cSage, 0.045, -1)
	s.fillEllipse(499, 415, 290, 30, cTeal, 0.055, -1)

	rng := rand.New(rand.NewSource(77))
	for i := 0; i < 165; i++ {
		x := rng.Float64() * 1100
		y := rng.Float64() * 510
		length := 9 + rng.Float64()*30
		a := 0.035 + rng.Float64()*0.075
		s.strokeSegment(x, y, x-length*0.23, y+length, 0.75+rng.Float64()*0.8, cBone, a, -1)
	}

	for i := 0; i < 24; i++ {
		x := 20 + rng.Float64()*920
		y := 270 + rng.Float64()*240
		r := 0.7 + rng.Float64()*2.0
		s.fillCircle(x, y, r, cMint, 0.10+rng.Float64()*0.24, -1)
	}

	// Subtle edge falloff keeps the eye on the character and moon.
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			dx := math.Abs(float64(x)-480) / 480
			dy := math.Abs(float64(y)-270) / 270
			edge := math.Max(dx, dy)
			if edge <= 0.76 {
				continue
			}
			a := smoothstep(0.76, 1.0, edge) * 0.18
			s.blend(x, y, cInk, a)
		}
	}
}

func finalizeSceneMasks(s *surface) {
	outline := s.masks[maskOutline]
	fill := s.masks[maskCharacterFill]
	for i := range outline {
		outline[i] = float32(math.Max(0, float64(outline[i]-fill[i]*0.92)))
	}
}
