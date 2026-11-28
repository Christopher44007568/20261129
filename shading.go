package main

import "math"

type LightRamp struct {
	Thresholds []float64
	Stops      []Color
	Softness   float64
}

func (r LightRamp) Sample(light float64) Color {
	light = clamp01(light)
	if len(r.Stops) == 0 {
		return C(1, 1, 1)
	}
	if len(r.Stops) == 1 || len(r.Thresholds) == 0 {
		return r.Stops[0]
	}

	band := 0
	for band < len(r.Thresholds) && light >= r.Thresholds[band] {
		band++
	}
	band = min(band, len(r.Stops)-1)
	result := r.Stops[band]

	if band > 0 {
		edge := r.Thresholds[band-1]
		if light <= edge+r.Softness {
			t := smoothstep(edge-r.Softness, edge+r.Softness, light)
			return r.Stops[band-1].Lerp(r.Stops[band], t)
		}
	}
	if band < len(r.Thresholds) {
		edge := r.Thresholds[band]
		if light >= edge-r.Softness {
			t := smoothstep(edge-r.Softness, edge+r.Softness, light)
			return r.Stops[band].Lerp(r.Stops[band+1], t)
		}
	}
	return result
}

type RimLight struct {
	Dir      Vec3
	Color    Color
	Strength float64
	Power    float64
}

type Lighting struct {
	Key       Vec3
	Fill      Vec3
	Rims      []RimLight
	Ramp      LightRamp
	Ambient   Color
	KeyColor  Color
	Exposure  float64
	Backlight bool
}

type SurfaceResult struct {
	Base      Color
	Rim       Color
	Final     Color
	Quantized Color
}

func defaultRamp() LightRamp {
	return LightRamp{
		Thresholds: []float64{0.31, 0.53, 0.75},
		Stops: []Color{
			C(0.20, 0.24, 0.46),
			C(0.48, 0.54, 0.78),
			C(0.95, 0.88, 0.82),
			C(1.35, 1.15, 0.88),
		},
		Softness: 0.018,
	}
}

func rotateLightingY(lights Lighting, yaw float64) Lighting {
	if math.Abs(yaw) < 1e-12 {
		return lights
	}
	rot := rotationY(yaw)
	lights.Key = rot.MulV(lights.Key)
	lights.Fill = rot.MulV(lights.Fill)
	rims := make([]RimLight, len(lights.Rims))
	copy(rims, lights.Rims)
	for i := range rims {
		rims[i].Dir = rot.MulV(rims[i].Dir)
	}
	lights.Rims = rims
	return lights
}

func studioLighting() Lighting {
	return Lighting{
		Key:      V(-0.52, 0.62, 0.68).Normalize(),
		Fill:     V(0.62, 0.18, 0.70).Normalize(),
		Ramp:     defaultRamp(),
		Ambient:  C(0.14, 0.17, 0.25),
		KeyColor: C(1.0, 0.91, 0.76),
		Exposure: 1.0,
		Rims: []RimLight{
			{
				Dir:      V(-0.80, 0.30, -0.52).Normalize(),
				Color:    C(0.34, 0.82, 0.91),
				Strength: 0.88,
				Power:    3.1,
			},
			{
				Dir:      V(0.76, 0.34, -0.56).Normalize(),
				Color:    C(1.00, 0.47, 0.24),
				Strength: 0.60,
				Power:    3.4,
			},
		},
	}
}

func backlitLighting() Lighting {
	return Lighting{
		Key:       V(0.12, 0.28, -0.95).Normalize(),
		Fill:      V(-0.30, 0.18, 0.62).Normalize(),
		Ramp:      defaultRamp(),
		Ambient:   C(0.08, 0.11, 0.19),
		KeyColor:  C(0.80, 0.88, 1.00),
		Exposure:  1.08,
		Backlight: true,
		Rims: []RimLight{
			{
				Dir:      V(0.84, 0.20, -0.49).Normalize(),
				Color:    C(0.20, 0.92, 1.00),
				Strength: 2.10,
				Power:    2.4,
			},
			{
				Dir:      V(-0.80, 0.38, -0.46).Normalize(),
				Color:    C(1.00, 0.38, 0.14),
				Strength: 1.55,
				Power:    2.7,
			},
		},
	}
}

func materialAlbedo(m Material) Color {
	switch m {
	case MatSkin:
		return C(0.96, 0.65, 0.48)
	case MatHair:
		return C(0.20, 0.15, 0.31)
	case MatJacket:
		return C(0.11, 0.47, 0.53)
	case MatJacketDark:
		return C(0.06, 0.25, 0.31)
	case MatShirt:
		return C(0.91, 0.77, 0.60)
	case MatScarf:
		return C(0.90, 0.23, 0.19)
	case MatEyeWhite:
		return C(0.98, 0.97, 0.93)
	case MatIris:
		return C(0.035, 0.040, 0.075)
	case MatMouth:
		return C(0.42, 0.055, 0.09)
	case MatBlush:
		return C(1.00, 0.38, 0.40)
	case MatButton:
		return C(1.00, 0.68, 0.20)
	default:
		return C(0.8, 0.8, 0.8)
	}
}

func materialSpecular(m Material) (strength, shininess float64) {
	switch m {
	case MatSkin:
		return 0.035, 22
	case MatHair:
		return 0.16, 30
	case MatJacket:
		return 0.07, 18
	case MatEyeWhite, MatIris:
		return 0.55, 54
	case MatButton:
		return 0.38, 36
	default:
		return 0.02, 16
	}
}

func shadeSurface(point, normal Vec3, material Material, viewPos Vec3, lights Lighting, rimEnabled bool) SurfaceResult {
	n := normal.Normalize()
	v := viewPos.Sub(point).Normalize()
	keyDot := n.Dot(lights.Key)
	fillDot := n.Dot(lights.Fill)

	keyWrapped := clamp01((keyDot + 0.18) / 1.18)
	light := clamp01(0.16 + 0.78*keyWrapped + 0.10*clamp01(fillDot))
	tone := lights.Ramp.Sample(light)
	albedo := materialAlbedo(material)

	base := albedo.MulColor(tone)
	base = base.Add(albedo.MulColor(lights.Ambient).Mul(0.24))

	specStrength, shininess := materialSpecular(material)
	h := lights.Key.Add(v).Normalize()
	spec := math.Pow(clamp01(n.Dot(h)), shininess) * specStrength
	spec *= clamp01((keyDot + 0.25) / 1.25)
	base = base.Add(lights.KeyColor.Mul(spec))

	var rim Color
	if rimEnabled {
		edge := 1 - clamp01(n.Dot(v))
		fresnel := math.Pow(edge, 1.55)
		contour := smoothstep(0.24, 0.74, fresnel)
		for _, light := range lights.Rims {
			facing := smoothstep(-0.18, 0.72, n.Dot(light.Dir))
			falloff := math.Pow(edge, light.Power)
			mask := contour * facing * (0.24 + 0.76*falloff)
			rim = rim.Add(light.Color.Mul(mask * light.Strength))
		}
	}

	return SurfaceResult{
		Base:      base,
		Rim:       rim,
		Final:     base.Add(rim),
		Quantized: tone,
	}
}

func toneMap(c Color, exposure float64) Color {
	x := c.Mul(exposure)
	return C(
		x.R/(1+x.R),
		x.G/(1+x.G),
		x.B/(1+x.B),
	)
}

func toSRGB(v float64) float64 {
	v = clamp01(v)
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}
