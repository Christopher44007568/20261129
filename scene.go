package main

import "math"

type Sphere struct {
	Center Vec3
	Radius float64
	MatID  int
}

type Material struct {
	Albedo Color
	Gloss  float64
}

var materials = []Material{
	{Albedo: C(0.72, 0.70, 0.66), Gloss: 0.05}, // 0 ground
	{Albedo: C(0.78, 0.22, 0.16), Gloss: 0.5},  // 1 red
	{Albedo: C(0.16, 0.38, 0.62), Gloss: 0.4},  // 2 blue
	{Albedo: C(0.85, 0.62, 0.18), Gloss: 0.6},  // 3 ochre
	{Albedo: C(0.30, 0.52, 0.30), Gloss: 0.3},  // 4 green
}

var spheres = []Sphere{
	{Center: V(-1.15, 0.65, 0.2), Radius: 0.65, MatID: 1},
	{Center: V(0.35, 0.5, -0.65), Radius: 0.5, MatID: 2},
	{Center: V(1.25, 0.4, 0.55), Radius: 0.4, MatID: 3},
	{Center: V(-0.1, 0.3, 1.05), Radius: 0.3, MatID: 4},
}

type Hit struct {
	T     float64
	P, N  Vec3
	MatID int
}

var lightDir = V(-0.55, -1.0, -0.35).Norm()

func intersectScene(ro, rd Vec3) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	found := false
	// Ground plane y = 0 (material 0).
	if math.Abs(rd.Y) > 1e-9 {
		t := -ro.Y / rd.Y
		if t > 1e-4 && t < best.T {
			p := ro.Add(rd.Mul(t))
			if math.Abs(p.X) < 30 && math.Abs(p.Z) < 30 {
				best = Hit{T: t, P: p, N: V(0, 1, 0), MatID: 0}
				found = true
			}
		}
	}
	for i := range spheres {
		s := &spheres[i]
		oc := ro.Sub(s.Center)
		b := oc.Dot(rd)
		c := oc.Dot(oc) - s.Radius*s.Radius
		disc := b*b - c
		if disc < 0 {
			continue
		}
		t := -b - math.Sqrt(disc)
		if t > 1e-4 && t < best.T {
			p := ro.Add(rd.Mul(t))
			best = Hit{T: t, P: p, N: p.Sub(s.Center).Norm(), MatID: s.MatID}
			found = true
		}
	}
	return best, found
}

func inShadow(p Vec3) bool {
	_, hit := intersectScene(p.Add(lightDir.Mul(-1e-3)), lightDir.Mul(-1))
	return hit
}

func shade(h Hit, rd Vec3) Color {
	mat := materials[h.MatID]
	albedo := mat.Albedo
	if h.MatID == 0 {
		// Subtle deterministic checker on the ground plane.
		cx := int(math.Floor(h.P.X))
		cz := int(math.Floor(h.P.Z))
		if (cx+cz)&1 == 0 {
			albedo = albedo.Mul(0.88)
		}
	}
	ndl := math.Max(0, h.N.Dot(lightDir.Mul(-1)))
	if inShadow(h.P) {
		ndl *= 0.25
	}
	diffuse := albedo.Mul(0.18 + 0.82*ndl)
	half := lightDir.Mul(-1).Sub(rd).Norm()
	spec := math.Pow(math.Max(0, h.N.Dot(half)), 48) * mat.Gloss * ndl
	return diffuse.Add(C(spec, spec, spec)).Clamp()
}
