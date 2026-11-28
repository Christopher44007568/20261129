package render

import (
	"math"

	"fabricball/internal/vec3"
	"fabricball/internal/weave"
)

type Light struct {
	Direction vec3.V
	Color     vec3.V
	Intensity float64
}

func pow5(x float64) float64 {
	x = math.Max(0, x)
	return x * x * x * x * x
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// shade applies a compact physically motivated cloth BRDF. Cotton and linen use
// broad matte specular; silk gets tight anisotropic yarn highlights and a
// colored Fresnel-like grazing sheen.
func shade(surf weave.Surface, viewDir, lightDir vec3.V, light Light, shadow float64) vec3.V {
	n := surf.Normal
	nl := vec3.Dot(n, lightDir)

	// Wrap diffuse keeps yarn crowns readable at grazing angles.
	wrap := (nl + 0.35) / 1.35
	diffuse := clamp(wrap, 0, 1) * light.Intensity
	ambient := vec3.New(0.16, 0.18, 0.21)
	skyFill := 0.10 * clamp(n.Y*0.5+0.5, 0, 1)

	color := vec3.Mul(surf.Albedo, vec3.Add(
		ambient,
		vec3.Add(
			vec3.New(skyFill, skyFill, skyFill),
			vec3.Scale(light.Color, diffuse*shadow),
		),
	))

	halfVec := vec3.Normalize(vec3.Add(lightDir, viewDir))
	nh := clamp(vec3.Dot(n, halfVec), 0, 1)
	rough := clamp(surf.Roughness, 0.04, 1)
	blinnPower := 2 / (rough * rough)
	blinn := math.Pow(nh, blinnPower) * surf.SpecLevel * shadow

	// Kajiya-Kay style anisotropic term: highlight depends on the angle
	// between the half vector and both continuous yarn directions.
	warpDot := vec3.Dot(halfVec, surf.WarpDir)
	weftDot := vec3.Dot(halfVec, surf.WeftDir)
	anisoPower := 2 / (rough * rough * (1 - 0.75*clamp(surf.Anisotropy, 0, 1)))
	aniso := (math.Pow(math.Max(0, 1-math.Abs(warpDot)), anisoPower) +
		math.Pow(math.Max(0, 1-math.Abs(weftDot)), anisoPower)) *
		surf.Anisotropy * surf.SpecLevel * 0.34 * shadow

	specColor := vec3.Lerp(vec3.New(0.08, 0.08, 0.08), light.Color, 0.35)
	color = vec3.Add(color, vec3.Scale(specColor, blinn+aniso))

	// Fresnel-like cloth sheen, strongest where the sphere bends away.
	nv := clamp(vec3.Dot(n, viewDir), 0, 1)
	sheen := surf.Sheen * pow5(1-nv) * (0.35 + 0.65*clamp(nl, 0, 1))
	color = vec3.Add(color, vec3.Scale(surf.SheenTint, sheen))

	return color
}

func toneMap(c vec3.V) vec3.V {
	// ACES filmic approximation, then sRGB gamma.
	ac := func(x float64) float64 {
		a := 2.51
		b := 0.03
		d := 2.43
		e := 0.59
		f := 0.14
		return clamp((x*(a*x+b))/(x*(d*x+e)+f), 0, 1)
	}
	mapped := vec3.New(ac(c.X), ac(c.Y), ac(c.Z))
	gamma := func(x float64) float64 { return math.Pow(x, 1/2.2) }
	return vec3.New(gamma(mapped.X), gamma(mapped.Y), gamma(mapped.Z))
}
