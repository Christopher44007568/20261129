package main

import "math"

// Material describes surface appearance. Missing materials are rendered
// with a magenta/grey checkerboard, never pure black.
type Material struct {
	Name    string
	Base    Vec3 // linear-ish RGB 0..1
	Present bool
}

type Mesh struct {
	Verts   []Vec3
	Normals []Vec3 // per-vertex, may be nil
	UVs     []Vec2 // per-vertex, may be nil
	Faces   [][3]int
	Mat     Material
}

// Asset is one catalog entry with real-world metadata.
type Asset struct {
	ID   string
	Name string
	Mesh Mesh
	// MaxDimMeters is the largest real-world dimension, used for the
	// scale reference bar and plausibility checks.
	MaxDimMeters float64
}

func cubeMesh(size float64, mat Material) Mesh {
	h := size / 2
	// per-face vertices: flat normals and a clean [0,1] UV unwrap per face
	type face struct {
		n          Vec3
		a, b, c, d Vec3 // counter-clockwise seen from outside
	}
	faces := []face{
		{Vec3{0, 0, 1}, Vec3{-h, -h, h}, Vec3{h, -h, h}, Vec3{h, h, h}, Vec3{-h, h, h}},
		{Vec3{0, 0, -1}, Vec3{h, -h, -h}, Vec3{-h, -h, -h}, Vec3{-h, h, -h}, Vec3{h, h, -h}},
		{Vec3{1, 0, 0}, Vec3{h, -h, h}, Vec3{h, -h, -h}, Vec3{h, h, -h}, Vec3{h, h, h}},
		{Vec3{-1, 0, 0}, Vec3{-h, -h, -h}, Vec3{-h, -h, h}, Vec3{-h, h, h}, Vec3{-h, h, -h}},
		{Vec3{0, 1, 0}, Vec3{-h, h, h}, Vec3{h, h, h}, Vec3{h, h, -h}, Vec3{-h, h, -h}},
		{Vec3{0, -1, 0}, Vec3{-h, -h, -h}, Vec3{h, -h, -h}, Vec3{h, -h, h}, Vec3{-h, -h, h}},
	}
	m := Mesh{Mat: mat}
	cornerUV := [4]Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	for _, f := range faces {
		base := len(m.Verts)
		for i, p := range []Vec3{f.a, f.b, f.c, f.d} {
			m.Verts = append(m.Verts, p)
			m.Normals = append(m.Normals, f.n)
			m.UVs = append(m.UVs, cornerUV[i])
		}
		m.Faces = append(m.Faces,
			[3]int{base, base + 1, base + 2},
			[3]int{base, base + 2, base + 3})
	}
	return m
}

func sphereMesh(radius float64, seg, rings int, mat Material) Mesh {
	m := Mesh{Mat: mat}
	for r := 0; r <= rings; r++ {
		phi := math.Pi * float64(r) / float64(rings)
		for s := 0; s <= seg; s++ {
			theta := 2 * math.Pi * float64(s) / float64(seg)
			p := Vec3{
				radius * math.Sin(phi) * math.Cos(theta),
				radius * math.Cos(phi),
				radius * math.Sin(phi) * math.Sin(theta),
			}
			m.Verts = append(m.Verts, p)
			m.Normals = append(m.Normals, p.Norm())
			m.UVs = append(m.UVs, Vec2{float64(s) / float64(seg), float64(r) / float64(rings)})
		}
	}
	idx := func(r, s int) int { return r*(seg+1) + s }
	for r := 0; r < rings; r++ {
		for s := 0; s < seg; s++ {
			a, b, c, d := idx(r, s), idx(r, s+1), idx(r+1, s+1), idx(r+1, s)
			m.Faces = append(m.Faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	return m
}

func torusMesh(R, r float64, seg, sides int, mat Material) Mesh {
	m := Mesh{Mat: mat}
	for i := 0; i <= seg; i++ {
		u := 2 * math.Pi * float64(i) / float64(seg)
		for j := 0; j <= sides; j++ {
			v := 2 * math.Pi * float64(j) / float64(sides)
			p := Vec3{
				(R + r*math.Cos(v)) * math.Cos(u),
				r * math.Sin(v),
				(R + r*math.Cos(v)) * math.Sin(u),
			}
			c := Vec3{R * math.Cos(u), 0, R * math.Sin(u)}
			m.Verts = append(m.Verts, p)
			m.Normals = append(m.Normals, p.Sub(c).Norm())
			m.UVs = append(m.UVs, Vec2{float64(i) / float64(seg), float64(j) / float64(sides)})
		}
	}
	idx := func(i, j int) int { return i*(sides+1) + j }
	for i := 0; i < seg; i++ {
		for j := 0; j < sides; j++ {
			a, b, c, d := idx(i, j), idx(i, j+1), idx(i+1, j+1), idx(i+1, j)
			m.Faces = append(m.Faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	return m
}

func coneMesh(radius, height float64, seg int, mat Material) Mesh {
	m := Mesh{Mat: mat}
	h := height / 2
	apex := Vec3{0, h, 0}
	for s := 0; s <= seg; s++ {
		t := 2 * math.Pi * float64(s) / float64(seg)
		p := Vec3{radius * math.Cos(t), -h, radius * math.Sin(t)}
		m.Verts = append(m.Verts, p)
		n := Vec3{math.Cos(t) * height, radius, math.Sin(t) * height}.Norm()
		m.Normals = append(m.Normals, n)
		m.UVs = append(m.UVs, Vec2{float64(s) / float64(seg), 1})
	}
	ai := len(m.Verts)
	m.Verts = append(m.Verts, apex)
	m.Normals = append(m.Normals, Vec3{0, 1, 0})
	m.UVs = append(m.UVs, Vec2{0.5, 0})
	for s := 0; s < seg; s++ {
		m.Faces = append(m.Faces, [3]int{s + 1, s, ai})
	}
	return m
}
