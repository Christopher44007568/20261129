package main

import "math"

// Object is a scene node. Helper marks declared auxiliary geometry
// (grids, rigs, reference planes) that framing must ignore.
type Object struct {
	Name     string
	Vertices []Vec3
	Edges    [][2]int
	Helper   bool
	Position Vec3 // node pivot; meaningful for empty nodes
}

// Scene is a flat list of objects.
type Scene struct {
	Objects []*Object
}

// genSphere builds a wireframe sphere (latitude rings + meridians).
func genSphere(name string, center Vec3, radius float64) *Object {
	obj := &Object{Name: name}
	const seg = 48
	ring := func(point func(t float64) Vec3) {
		base := len(obj.Vertices)
		for i := 0; i < seg; i++ {
			t := 2 * math.Pi * float64(i) / seg
			obj.Vertices = append(obj.Vertices, point(t))
			obj.Edges = append(obj.Edges, [2]int{base + i, base + (i+1)%seg})
		}
	}
	for _, lat := range []float64{-60, -30, 0, 30, 60} {
		phi := lat * math.Pi / 180
		r := radius * math.Cos(phi)
		y := center.Y + radius*math.Sin(phi)
		ring(func(t float64) Vec3 {
			return Vec3{center.X + r*math.Cos(t), y, center.Z + r*math.Sin(t)}
		})
	}
	for m := 0; m < 8; m++ {
		theta := math.Pi * float64(m) / 8
		dx, dz := math.Cos(theta), math.Sin(theta)
		ring(func(t float64) Vec3 {
			return Vec3{
				center.X + radius*math.Cos(t)*dx,
				center.Y + radius*math.Sin(t),
				center.Z + radius*math.Cos(t)*dz,
			}
		})
	}
	return obj
}

// genCube builds a unit-cube-style wireframe box mesh.
func genCube(name string, center Vec3, half float64) *Object {
	obj := &Object{Name: name}
	for sx := -1.0; sx <= 1; sx += 2 {
		for sy := -1.0; sy <= 1; sy += 2 {
			for sz := -1.0; sz <= 1; sz += 2 {
				obj.Vertices = append(obj.Vertices,
					center.Add(Vec3{sx * half, sy * half, sz * half}))
			}
		}
	}
	obj.Edges = [][2]int{
		{0, 1}, {1, 3}, {3, 2}, {2, 0},
		{4, 5}, {5, 7}, {7, 6}, {6, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	return obj
}

// genGrid builds a declared-auxiliary reference grid.
func genGrid(name string, half, step float64, y float64) *Object {
	obj := &Object{Name: name, Helper: true}
	for x := -half; x <= half+1e-9; x += step {
		base := len(obj.Vertices)
		obj.Vertices = append(obj.Vertices, Vec3{x, y, -half}, Vec3{x, y, half})
		obj.Edges = append(obj.Edges, [2]int{base, base + 1})
		base = len(obj.Vertices)
		obj.Vertices = append(obj.Vertices, Vec3{-half, y, x}, Vec3{half, y, x})
		obj.Edges = append(obj.Edges, [2]int{base, base + 1})
	}
	return obj
}

// BuildDemoScene creates a scene exhibiting the framing bug:
// a normal model, a corrupted mesh with one stray vertex, a huge
// declared-auxiliary grid, and an empty locator node.
func BuildDemoScene() *Scene {
	s := &Scene{}
	s.Objects = append(s.Objects, genSphere("Hero_Body", Vec3{0, 0, 0}, 1.0))
	s.Objects = append(s.Objects, genCube("Prop_Crate", Vec3{1.8, 0.4, 0.6}, 0.35))

	debris := genCube("Debris_Corrupt", Vec3{-1.6, -0.3, -0.8}, 0.3)
	debris.Vertices = append(debris.Vertices, Vec3{400, 120, -300}) // stray vertex
	s.Objects = append(s.Objects, debris)

	s.Objects = append(s.Objects, genGrid("Ref_GroundGrid", 60, 6, -1.2))
	s.Objects = append(s.Objects, &Object{
		Name:     "FX_Locator",
		Position: Vec3{0.5, 1.6, 0.8},
	})
	return s
}
