package main

import "math"

type Part struct {
	Name    string
	Tag     string
	Mesh    *Mesh
	Pos     Vec3
	Explode Vec3
	Tint    Color
}

func assembly() []*Part {
	const seg = 36
	parts := []*Part{
		{Name: "BASE PLATE", Tag: "P1", Mesh: boxMesh(120, 120, 16),
			Pos: V(0, 0, 8), Explode: V(0, 0, -30)},
		{Name: "LOWER HOUSING", Tag: "P2", Mesh: cylMesh(45, 50, seg),
			Pos: V(0, 0, 41), Explode: V(0, 0, 0)},
		{Name: "GASKET", Tag: "P3", Mesh: cylMesh(52, 6, seg),
			Pos: V(0, 0, 69), Explode: V(0, 0, 22)},
		{Name: "UPPER HOUSING", Tag: "P4", Mesh: cylMesh(45, 40, seg),
			Pos: V(0, 0, 92), Explode: V(0, 0, 46)},
		{Name: "SHAFT", Tag: "P5", Mesh: cylMesh(12, 150, seg),
			Pos: V(0, 0, 85), Explode: V(0, 0, 105)},
		{Name: "TOP CAP", Tag: "P6", Mesh: cylMesh(20, 18, seg),
			Pos: V(0, 0, 155), Explode: V(0, 0, 76)},
	}
	tints := []Color{
		RGB(1.00, 1.00, 1.00), RGB(0.90, 0.97, 1.04), RGB(1.02, 0.98, 0.92),
		RGB(0.94, 1.00, 1.02), RGB(1.03, 0.99, 0.95), RGB(0.92, 0.95, 1.05),
	}
	for i, p := range parts {
		p.Tint = tints[i%len(tints)]
	}
	bolt := cylMesh(6, 30, 16)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.5707963 + 0.7853982
		x, y := 38*math.Cos(a), 38*math.Sin(a)
		tag := ""
		name := "BOLT"
		if i == 0 {
			tag = "P7"
			name = "BOLT X4"
		}
		parts = append(parts, &Part{
			Name: name, Tag: tag, Mesh: bolt,
			Pos: V(x, y, 66), Explode: V(1.3*x, 1.3*y, 38),
			Tint: RGB(0.96, 0.96, 1.02),
		})
	}
	return parts
}
