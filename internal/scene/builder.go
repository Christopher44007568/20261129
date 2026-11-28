package scene

import "gamutmap/internal/colorfx"

const (
	outW    = 960
	outH    = 640
	headerH = 48
	super   = 2
)

// Route is the protected primary route polyline in output coordinates.
var Route = [][2]int{
	{70, 470}, {210, 430}, {330, 350}, {470, 330},
	{610, 250}, {720, 180}, {860, 150},
}

// Warnings are alert markers placed on the route in output coordinates.
var Warnings = [][2]int{
	{330, 350},
	{610, 250},
}

// Build renders the device-neutral map into a supersampled scene buffer.
func Build() *Scene {
	sc := &Scene{
		W:     outW * super,
		H:     outH * super,
		Scale: super,
	}
	sc.Pix = make([]Pixel, sc.W*sc.H)

	// Base paper.
	p := colPaper
	fill(sc, LayerPaper, p[0], p[1], p[2])

	// Water body (river) along the lower-left.
	w := colWater
	fillPolygon(sc, poly([][2]int{
		{-20, 560}, {120, 500}, {300, 480}, {520, 540}, {760, 590},
		{980, 580}, {980, 680}, {-20, 680},
	}), LayerWater, w[0], w[1], w[2])

	// Parks.
	g := colPark
	fillEllipse(sc, ss(180), ss(230), ss(95), ss(70), LayerPark, g[0], g[1], g[2])
	fillEllipse(sc, ss(720), ss(430), ss(110), ss(80), LayerPark, g[0], g[1], g[2])

	// Urban blocks.
	u := colUrban
	for _, b := range [][4]int{
		{300, 120, 420, 230},
		{440, 110, 560, 200},
		{120, 330, 250, 400},
		{560, 380, 660, 470},
	} {
		fillRect(sc, ss(b[0]), ss(b[1]), ss(b[2]), ss(b[3]), LayerUrban, u[0], u[1], u[2])
	}

	// Wide-gamut accent districts (out-of-sRGB colors).
	nt := colNeonTeal
	fillPolygon(sc, poly([][2]int{
		{40, 90}, {150, 70}, {200, 150}, {140, 210}, {40, 190},
	}), LayerNeonTeal, nt[0], nt[1], nt[2])
	nm := colNeonMagenta
	fillPolygon(sc, poly([][2]int{
		{780, 250}, {900, 240}, {940, 330}, {860, 380}, {770, 340},
	}), LayerNeonMagenta, nm[0], nm[1], nm[2])

	// Minor road grid.
	drawRoads(sc)

	// Highlight / glare sources (HDR content above SDR white).
	gl1 := glareNits(6.0)
	fillEllipse(sc, ss(870), ss(90), ss(26), ss(26), LayerGlare, gl1[0], gl1[1], gl1[2])
	gl2 := glareNits(3.0)
	fillEllipse(sc, ss(470), ss(440), ss(15), ss(15), LayerGlare, gl2[0], gl2[1], gl2[2])

	// Protected route: dark outline then blue core.
	drawPolyline(sc, Route, 12, LayerRouteEdge, RouteEdgeColor)
	drawPolyline(sc, Route, 7, LayerRouteCore, RouteCoreColor)

	// Warning diamonds on the route.
	for _, c := range Warnings {
		drawDiamond(sc, c, 16, LayerWarningEdge, WarningEdgeColor)
		drawDiamond(sc, c, 11, LayerWarningFill, WarningFillColor)
	}

	return sc
}

// Layer values for wide-gamut accents are background (non-key) layers.
const (
	LayerNeonTeal    Layer = LayerPanel + 1
	LayerNeonMagenta Layer = LayerPanel + 2
)

func glareNits(level float64) [3]float64 {
	// Near-white highlight scaled above SDR reference white.
	r, g, b := nits(0.98, 0.97, 0.95, colorfx.SDRWhiteNits*level)
	return [3]float64{r, g, b}
}

func ss(v int) int { return v * super }

func poly(pts [][2]int) [][2]int {
	out := make([][2]int, len(pts))
	for i, p := range pts {
		out[i] = [2]int{ss(p[0]), ss(p[1])}
	}
	return out
}

func drawRoads(sc *Scene) {
	c := colRoad
	horizontal := []int{140, 250, 360, 470}
	for _, y := range horizontal {
		drawLine(sc, ss(20), ss(y), ss(940), ss(y), 3, LayerRoadMinor, c[0], c[1], c[2])
	}
	vertical := []int{280, 500, 700, 840}
	for _, x := range vertical {
		drawLine(sc, ss(x), ss(60), ss(x), ss(590), 3, LayerRoadMinor, c[0], c[1], c[2])
	}
}

func drawPolyline(sc *Scene, pts [][2]int, widthOut int, l Layer, k KeyColor) {
	c := keyNits(k)
	for i := 0; i+1 < len(pts); i++ {
		drawLine(sc, ss(pts[i][0]), ss(pts[i][1]), ss(pts[i+1][0]), ss(pts[i+1][1]),
			ss(widthOut), l, c[0], c[1], c[2])
	}
}

// keyNits converts a protected sRGB-encoded key color to linear Rec.2020
// absolute luminance so it can travel through the scene buffer.
func keyNits(k KeyColor) [3]float64 {
	lin := colorfx.SRGBLinearFromEncoded(
		float64(k.EncodedR)/255,
		float64(k.EncodedG)/255,
		float64(k.EncodedB)/255,
	)
	wide := colorfx.Rec2020FromSRGBLinear(lin)
	r, g, b := nits(wide.X, wide.Y, wide.Z, colorfx.SDRWhiteNits)
	return [3]float64{r, g, b}
}

func drawDiamond(sc *Scene, center [2]int, radiusOut int, l Layer, k KeyColor) {
	cx, cy := ss(center[0]), ss(center[1])
	r := ss(radiusOut)
	pts := [][2]int{
		{cx, cy - r}, {cx + r, cy}, {cx, cy + r}, {cx - r, cy},
	}
	c := keyNits(k)
	fillPolygon(sc, pts, l, c[0], c[1], c[2])
}

// drawLine rasterizes a thick segment by stamping disks along the segment.
// It produces anti-aliased coverage through supersampling.
func drawLine(sc *Scene, x0, y0, x1, y1, thickness int, l Layer, r, g, b float64) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	steps := max(dx, dy)
	if steps == 0 {
		steps = 1
	}
	radius := thickness / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(float64(x0) + t*float64(x1-x0))
		y := int(float64(y0) + t*float64(y1-y0))
		fillEllipse(sc, x, y, radius, radius, l, r, g, b)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
