package render

import "math"

func ggx(n, h Vec3, rough float64) float64 {
	a := rough * rough
	a2 := a * a
	ndh := clampf(n.Dot(h), 1e-4, 1)
	d := (ndh*ndh)*(a2-1) + 1
	return a2 / (math.Pi * d * d)
}

func schlickGGX(ndv, k float64) float64 { return ndv / (ndv*(1-k) + k) }

func smith(n, v, l Vec3, rough float64) float64 {
	r := rough + 1
	k := (r * r) / 8
	return schlickGGX(clampf(n.Dot(v), 1e-4, 1), k) *
		schlickGGX(clampf(n.Dot(l), 1e-4, 1), k)
}

func fresnelSchlick(cosTheta, f0 float64) float64 {
	return f0 + (1-f0)*powf(1-clampf(cosTheta, 0, 1), 5)
}

// shade evaluates direct lighting for one surface hit.
func (sc *Scene) shade(h *Hit, viewDir Vec3, rng func() float64) Vec3 {
	n := h.Mat.Normal
	v := viewDir.Scale(-1).Norm()
	albedo := h.Mat.Albedo
	rough := clampf(h.Mat.Rough, 0.06, 0.95)
	metal := h.Mat.Metalness

	// Hemispheric ambient: sky light from above, dim bounce from the ground.
	sky := sc.Ambient.Scale(0.55 + 0.35*n.Y)
	bounce := Vec3{0.12, 0.11, 0.1}.Scale(0.5 - 0.5*n.Y)
	color := sky.Add(bounce).Mul(albedo)

	for _, light := range sc.Lights {
		// Soft directional light: small random cone samples.
		ld := jitterDirection(light.Dir.Norm(), light.Radius, rng)
		origin := h.Point.Add(n.Scale(1e-3))
		dist := 1e4
		if sc.shadowed(origin, ld, dist) {
			continue
		}
		nl := clampf(n.Dot(ld), 0, 1)
		if nl <= 0 {
			continue
		}
		half := ld.Add(v).Norm()
		ndf := ggx(n, half, rough)
		vis := smith(n, v, ld, rough)
		f0 := 0.04*(1-metal) + metal
		fresnel := fresnelSchlick(clampf(half.Dot(v), 0, 1), f0)
		spec := (ndf * vis * fresnel) / (4*clampf(n.Dot(v), 1e-4, 1)*nl + 1e-4)
		kd := (1 - fresnel) * (1 - metal)

		diffuse := albedo.Scale(kd / math.Pi)
		specular := light.Color.Scale(spec)
		color = color.Add(diffuse.Add(specular).Scale(nl * light.Intensity))
	}
	return color
}

func jitterDirection(base Vec3, radius float64, rng func() float64) Vec3 {
	if radius <= 0 {
		return base
	}
	// Build a tangent frame and offset within a small cone.
	up := Vec3{0, 1, 0}
	if math.Abs(base.Y) > 0.95 {
		up = Vec3{1, 0, 0}
	}
	t := base.Cross(up).Norm()
	b := base.Cross(t).Norm()
	ang := rng() * 2 * math.Pi
	r := radius * math.Sqrt(rng())
	return base.
		Add(t.Scale(r * math.Cos(ang))).
		Add(b.Scale(r * math.Sin(ang))).Norm()
}
