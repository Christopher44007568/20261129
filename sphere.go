package main

import "math"

type vec3 struct {
	x, y, z float64
}

func normalize(v vec3) vec3 {
	n := math.Sqrt(v.x*v.x + v.y*v.y + v.z*v.z)
	if n == 0 {
		return vec3{}
	}
	return vec3{v.x / n, v.y / n, v.z / n}
}

func dot(a, b vec3) float64 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

func reflectVec(n, l vec3) vec3 {
	d := dot(n, l)
	return vec3{2*d*n.x - l.x, 2*d*n.y - l.y, 2*d*n.z - l.z}
}

func toneMap(c RGB) RGB {
	f := func(v float64) float64 {
		return 1 - math.Exp(-math.Max(0, v)*1.35)
	}
	return RGB{f(c.R), f(c.G), f(c.B)}
}

func gammaEncode(c RGB) RGB {
	f := func(v float64) float64 { return math.Pow(math.Max(0, math.Min(1, v)), 1/2.2) }
	return RGB{f(c.R), f(c.G), f(c.B)}
}

func shadeSurface(s Surface, n vec3, accent RGB) RGB {
	key := normalize(vec3{x: -0.48, y: 0.72, z: 0.58})
	fill := normalize(vec3{x: 0.65, y: -0.08, z: 0.42})
	view := vec3{0, 0, 1}
	half := normalize(vec3{
		x: key.x + view.x, y: key.y + view.y, z: key.z + view.z,
	})
	ndl := math.Max(0, dot(n, key))
	fillLight := math.Max(0, dot(n, fill))
	facing := math.Max(0, dot(n, view))
	specPower := 8 + (1-s.Roughness)*150
	spec := math.Pow(math.Max(0, dot(n, half)), specPower) * (1 - s.Roughness*0.65)
	fresnel := math.Pow(1-facing, 3.2)
	ao := 0.38 + 0.62*facing
	envT := clamp01(0.5 + 0.5*n.y)
	env := rgb(0.035, 0.065, 0.08).Mix(rgb(0.28, 0.48, 0.52), envT)

	base := s.Base.Scale(ao*(0.5+0.55*ndl) + fillLight*0.09)
	specColor := rgb(1, 0.98, 0.93).Scale(spec * (1 - s.Metallic*0.6))
	metalTint := s.Base.Mul(env).Scale(s.Metallic * (0.8 + ndl*0.7))
	rim := accent.Scale(fresnel * 0.11)
	emission := s.Base.Scale(s.Emission)
	return toneMap(base.Add(specColor).Add(metalTint).Add(env.Scale(fresnel * 0.22)).Add(rim).Add(emission))
}

func diagnosticShade(n vec3, lx, ly float64, accent RGB, mode string) RGB {
	stripes := fract((lx+ly)*5.3 + 0.18)
	band := stripes < 0.43
	base := rgb(0.06, 0.055, 0.065)
	if band {
		base = accent.Scale(0.55)
	}
	if mode == "diagnostic-topology" || mode == "diagnostic-missing" {
		check := (int(math.Floor((lx+1)*7))+int(math.Floor((ly+1)*7)))%2 == 0
		if check {
			base = accent.Scale(0.38)
		}
	}
	view := vec3{0, 0, 1}
	key := normalize(vec3{x: -0.48, y: 0.7, z: 0.56})
	half := normalize(vec3{x: key.x, y: key.y, z: key.z + 1})
	ndl := math.Max(0, dot(n, key))
	spec := math.Pow(math.Max(0, dot(n, half)), 44)
	facing := math.Max(0, dot(n, view))
	ao := 0.42 + 0.58*facing
	out := base.Scale(ao * (0.55 + ndl*0.8))
	out = out.Add(rgb(1, 1, 1).Scale(spec * 0.5))
	out = out.Add(accent.Scale(math.Pow(1-facing, 3) * 0.28))
	return toneMap(out)
}

func (c *Canvas) dashedRing(cx, cy, radius, width float64, color RGBA) {
	const segments = 28
	for i := 0; i < segments; i++ {
		if i%2 == 1 {
			continue
		}
		a0 := float64(i) / segments * math.Pi * 2
		a1 := float64(i+1) / segments * math.Pi * 2
		c.Line(
			cx+math.Cos(a0)*radius, cy+math.Sin(a0)*radius,
			cx+math.Cos(a1)*radius, cy+math.Sin(a1)*radius,
			width, color)
	}
}

func (c *Canvas) warningIcon(cx, cy, radius float64, accent RGBA) {
	c.Circle(cx, cy, radius*0.34, rgba(8, 10, 14, 220))
	c.Ring(cx, cy, radius*0.34, 2.2, accent)
	c.TextCentered(int(cx), int(cy-radius*0.18), int(math.Max(2, radius/19)), accent, "!")
}

// drawSphere renders either the evaluated graph material or a diagnostic
// material. The invalid path intentionally uses a high-contrast hazard shader
// so a blocked preview can never be mistaken for an empty viewport.
func drawSphere(c *Canvas, cx, cy, radius float64, program *MaterialProgram, mode string, accent RGBA) {
	c.Ellipse(cx, cy+radius*0.83, radius*0.82, radius*0.15, rgba(0, 0, 0, 120))
	c.Circle(cx, cy, radius*1.035, rgba(0, 0, 0, 100))

	hiRadius := radius * float64(c.SS)
	hiCX := cx * float64(c.SS)
	hiCY := cy * float64(c.SS)
	x0 := int(math.Floor(hiCX - hiRadius - 2))
	x1 := int(math.Ceil(hiCX + hiRadius + 2))
	y0 := int(math.Floor(hiCY - hiRadius - 2))
	y1 := int(math.Ceil(hiCY + hiRadius + 2))
	accentRGB := RGB{
		R: float64(accent.R) / 255,
		G: float64(accent.G) / 255,
		B: float64(accent.B) / 255,
	}
	envAccent := accentRGB.Scale(0.3)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			lx := (float64(px) + 0.5 - hiCX) / hiRadius
			ly := (float64(py) + 0.5 - hiCY) / hiRadius
			r2 := lx*lx + ly*ly
			if r2 > 1.04 {
				continue
			}
			r := math.Sqrt(r2)
			coverage := clamp01((1 - r) * float64(c.SS) * 1.2)
			if coverage <= 0 {
				continue
			}
			lz := math.Sqrt(math.Max(0.0001, 1-r2))
			n := vec3{x: lx, y: -ly, z: lz}
			var col RGB
			if mode == "valid" && program != nil {
				surface := program.Evaluate(Sample{
					U: clamp01(0.5 + lx*0.47),
					V: clamp01(0.5 + ly*0.47),
				})
				col = shadeSurface(surface, n, envAccent)
			} else {
				col = diagnosticShade(n, lx, ly, accentRGB, mode)
			}
			c.blendHi(px, py, toRGBA(gammaEncode(col)), coverage)
		}
	}
	if mode != "valid" {
		c.dashedRing(cx, cy, radius*1.06, 2, accent)
		c.warningIcon(cx, cy, radius, accent)
	}
	c.Ring(cx, cy, radius*0.995, 1.15, rgba(235, 245, 248, 18))
}
