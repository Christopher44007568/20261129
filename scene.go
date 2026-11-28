package impostor

import "math"

func hexColor(v uint32) Color {
	lin := func(c uint32) float64 { return math.Pow(float64(c)/255, 2.2) }
	return C(lin((v>>16)&255), lin((v>>8)&255), lin(v&255))
}

var (
	matSteel = Material{
		Base: hexColor(0x3d444b), Roughness: 0.34, Metallic: 0.86, Specular: 0.86, MaterialID: 1,
	}
	matDarkSteel = Material{
		Base: hexColor(0x20262b), Roughness: 0.43, Metallic: 0.78, Specular: 0.7, MaterialID: 2,
	}
	matPumpTeal = Material{
		Base: hexColor(0x0c6668), Roughness: 0.28, Metallic: 0.16, Specular: 0.62, MaterialID: 3,
	}
	matMotorBlue = Material{
		Base: hexColor(0x1b4268), Roughness: 0.32, Metallic: 0.22, Specular: 0.58, MaterialID: 4,
	}
	matSafety = Material{
		Base: hexColor(0xd48a0b), Roughness: 0.38, Metallic: 0.08, Specular: 0.46, MaterialID: 5,
	}
	matCopper = Material{
		Base: hexColor(0x8d552b), Roughness: 0.26, Metallic: 0.94, Specular: 0.92, MaterialID: 6,
	}
	matBrass = Material{
		Base: hexColor(0xa8771c), Roughness: 0.21, Metallic: 0.96, Specular: 0.96, MaterialID: 7,
	}
	matRubber = Material{
		Base: hexColor(0x111416), Roughness: 0.86, Metallic: 0.0, Specular: 0.18, MaterialID: 8,
	}
	matCabinet = Material{
		Base: hexColor(0x66727a), Roughness: 0.46, Metallic: 0.32, Specular: 0.4, MaterialID: 9,
	}
	matLabel = Material{
		Base: hexColor(0xd8dedb), Roughness: 0.6, Metallic: 0.0, Specular: 0.22, MaterialID: 10,
	}
)

func addBoltRing(m *Mesh, center, axis Vec3, radius float64, count int, mat Material) {
	axis = axis.Normalize()
	u, v := basisForAxis(axis)
	for i := 0; i < count; i++ {
		a := 2 * math.Pi * float64(i) / float64(count)
		p := center.Add(u.Mul(math.Cos(a) * radius)).Add(v.Mul(math.Sin(a) * radius))
		m.AddCylinder(p, axis, 0.075, 0.15, 6, false, matBrass)
	}
}

func addFlange(m *Mesh, center, axis Vec3, radius, thickness float64, mat Material) {
	axis = axis.Normalize()
	m.AddCylinder(center, axis, radius, thickness, 28, true, mat)
	m.AddCylinder(center.Add(axis.Mul(thickness*0.62)), axis, radius*0.56, thickness*0.36, 24, true, matDarkSteel)
	addBoltRing(m, center.Add(axis.Mul(thickness*0.28)), axis, radius*0.74, 8, mat)
}

func addPipePath(m *Mesh, points []Vec3, radius float64, mat Material) {
	for i := 0; i+1 < len(points); i++ {
		m.AddCylinderBetween(points[i], points[i+1], radius, 18, true, mat)
		if i > 0 {
			m.AddSphere(points[i], V3(radius*1.04, radius*1.04, radius*1.04), 18, 8, mat)
		}
	}
}

func addCabinet(m *Mesh) {
	center := V3(3.05, 0.05, -1.18)
	m.AddBox(center, V3(0.62, 0.86, 0.28), matCabinet)
	m.AddBox(V3(3.05, 0.05, -0.885), V3(0.59, 0.82, 0.035), matCabinet)
	m.AddBox(V3(3.05, 0.53, -0.845), V3(0.38, 0.075, 0.012), matLabel)
	m.AddBox(V3(3.05, 0.30, -0.845), V3(0.38, 0.075, 0.012), matLabel)
	m.AddBox(V3(3.38, -0.02, -0.835), V3(0.025, 0.11, 0.02), matBrass)
	m.AddBox(V3(2.72, -0.55, -0.84), V3(0.24, 0.055, 0.018), matDarkSteel)
	m.AddBox(V3(2.72, -0.69, -0.84), V3(0.24, 0.055, 0.018), matDarkSteel)
	m.AddCylinder(V3(3.05, -1.03, -1.18), V3(0, 1, 0), 0.08, 0.34, 10, true, matDarkSteel)
}

func BuildIndustrialPump() *Mesh {
	m := NewMesh()

	// Skid and deck.
	m.AddBox(V3(0, -1.19, 0), V3(4.2, 0.10, 1.62), matDarkSteel)
	m.AddBox(V3(0, -1.02, -1.50), V3(4.18, 0.17, 0.185), matSteel)
	m.AddBox(V3(0, -1.02, 1.50), V3(4.18, 0.17, 0.185), matSteel)
	for _, x := range []float64{-3.55, -1.6, 0.4, 2.3, 3.6} {
		m.AddBox(V3(x, -0.98, 0), V3(0.16, 0.13, 1.55), matSteel)
	}
	for _, x := range []float64{-3.3, 3.3} {
		for _, z := range []float64{-1.47, 1.47} {
			m.AddCylinder(V3(x, -1.03, z), V3(0, 1, 0), 0.20, 0.18, 10, true, matRubber)
		}
	}

	// Pump body, flanges, and pedestal.
	m.AddCylinder(V3(-1.55, 0.10, 0), V3(1, 0, 0), 1.02, 1.72, 36, true, matPumpTeal)
	m.AddCylinder(V3(-2.44, 0.10, 0), V3(1, 0, 0), 1.13, 0.20, 36, true, matPumpTeal)
	addFlange(m, V3(-2.58, 0.10, 0), V3(-1, 0, 0), 1.12, 0.20, matPumpTeal)
	m.AddCylinder(V3(-1.55, -0.66, 0), V3(0, 1, 0), 0.22, 0.68, 16, true, matSteel)
	m.AddBox(V3(-1.55, -0.78, 0), V3(0.98, 0.16, 0.72), matDarkSteel)
	m.AddCylinder(V3(-1.17, 0.96, 0.05), V3(0, 1, 0), 0.31, 0.86, 24, true, matPumpTeal)
	addFlange(m, V3(-1.17, 1.43, 0.05), V3(0, 1, 0), 0.58, 0.14, matPumpTeal)
	m.AddCylinder(V3(-1.17, 1.60, 0.05), V3(0, 1, 0), 0.22, 0.22, 18, true, matBrass)

	// Suction line and elbow.
	addPipePath(m, []Vec3{
		V3(-2.66, 0.10, 0),
		V3(-3.48, 0.10, 0),
		V3(-3.78, 0.32, 0),
		V3(-3.78, 1.02, 0),
	}, 0.29, matPumpTeal)
	addFlange(m, V3(-3.78, 1.22, 0), V3(0, 1, 0), 0.47, 0.14, matPumpTeal)

	// Coupling guard, motor, cooling ribs, and fan shroud.
	m.AddBox(V3(-0.30, 0.02, 0), V3(0.43, 0.55, 0.58), matSafety)
	m.AddCylinder(V3(1.38, 0.04, 0), V3(1, 0, 0), 0.82, 2.20, 36, true, matMotorBlue)
	for i := 0; i < 9; i++ {
		x := 0.43 + float64(i)*0.22
		m.AddCylinder(V3(x, 0.04, 0), V3(1, 0, 0), 0.855, 0.055, 32, true, matMotorBlue)
	}
	m.AddCylinder(V3(2.52, 0.04, 0), V3(1, 0, 0), 0.88, 0.18, 32, true, matSteel)
	m.AddCylinder(V3(2.72, 0.04, 0), V3(1, 0, 0), 0.68, 0.23, 28, true, matDarkSteel)
	m.AddCylinder(V3(2.84, 0.04, 0), V3(1, 0, 0), 0.20, 0.08, 18, true, matBrass)
	m.AddBox(V3(1.35, 1.02, 0), V3(0.45, 0.18, 0.43), matMotorBlue)
	m.AddBox(V3(1.35, 1.22, 0), V3(0.33, 0.035, 0.30), matDarkSteel)
	m.AddBox(V3(1.38, -0.69, 0), V3(1.24, 0.18, 0.64), matDarkSteel)

	// Rear pipework and hand valve.
	addPipePath(m, []Vec3{
		V3(1.38, 0.04, 0.80),
		V3(1.38, 0.04, 1.20),
		V3(2.58, 0.04, 1.20),
		V3(2.84, 0.42, 1.20),
		V3(2.84, 1.18, 1.20),
	}, 0.17, matCopper)
	m.AddCylinder(V3(2.84, 1.27, 1.20), V3(0, 1, 0), 0.34, 0.28, 10, false, matBrass)
	m.AddTorus(V3(2.84, 1.67, 1.20), V3(0, 0, 1), 0.31, 0.055, 28, 8, matSteel)
	m.AddCylinder(V3(2.84, 1.67, 1.20), V3(0, 0, 1), 0.075, 0.54, 12, true, matBrass)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		m.AddCylinderBetween(
			V3(2.84, 1.67, 1.20),
			V3(2.84+math.Cos(a)*0.31, 1.67+math.Sin(a)*0.31, 1.20),
			0.026, 8, true, matSteel,
		)
	}

	// Cabinet, label plates, and low conduit.
	addCabinet(m)
	m.AddBox(V3(-1.55, 0.76, 0.93), V3(0.31, 0.15, 0.018), matLabel)
	m.AddBox(V3(1.38, 0.30, 0.825), V3(0.36, 0.10, 0.018), matLabel)
	addPipePath(m, []Vec3{
		V3(2.72, -0.86, -1.43),
		V3(3.28, -0.86, -1.43),
		V3(3.54, -0.62, -1.35),
		V3(3.54, -0.10, -1.35),
	}, 0.095, matDarkSteel)

	return m
}
