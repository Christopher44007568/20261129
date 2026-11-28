package main

import "math"

type Face struct {
	Idx    []int
	Normal Vec3
}

type Edge struct {
	A, B   int
	F0, F1 int
	Sharp  bool
}

type Mesh struct {
	Verts []Vec3
	Faces []Face
	Edges []Edge
	Tris  [][3]Vec3
}

func (m *Mesh) finalize() {
	for i := range m.Faces {
		f := &m.Faces[i]
		a, b, c := m.Verts[f.Idx[0]], m.Verts[f.Idx[1]], m.Verts[f.Idx[2]]
		f.Normal = b.Sub(a).Cross(c.Sub(a)).Norm()
	}
	type key struct{ a, b int }
	em := map[key]int{}
	for fi, f := range m.Faces {
		n := len(f.Idx)
		for i := 0; i < n; i++ {
			a, b := f.Idx[i], f.Idx[(i+1)%n]
			if a > b {
				a, b = b, a
			}
			k := key{a, b}
			if ei, ok := em[k]; ok {
				m.Edges[ei].F1 = fi
			} else {
				em[k] = len(m.Edges)
				m.Edges = append(m.Edges, Edge{A: k.a, B: k.b, F0: fi, F1: -1})
			}
		}
	}
	for i := range m.Edges {
		e := &m.Edges[i]
		if e.F1 < 0 {
			e.Sharp = true
			continue
		}
		d := m.Faces[e.F0].Normal.Dot(m.Faces[e.F1].Normal)
		e.Sharp = d < math.Cos(25*math.Pi/180)
	}
	for _, f := range m.Faces {
		for i := 1; i+1 < len(f.Idx); i++ {
			m.Tris = append(m.Tris, [3]Vec3{
				m.Verts[f.Idx[0]], m.Verts[f.Idx[i]], m.Verts[f.Idx[i+1]],
			})
		}
	}
}

func boxMesh(sx, sy, sz float64) *Mesh {
	hx, hy, hz := sx/2, sy/2, sz/2
	m := &Mesh{Verts: []Vec3{
		V(-hx, -hy, -hz), V(hx, -hy, -hz), V(hx, hy, -hz), V(-hx, hy, -hz),
		V(-hx, -hy, hz), V(hx, -hy, hz), V(hx, hy, hz), V(-hx, hy, hz),
	}}
	for _, idx := range [][]int{
		{0, 3, 2, 1}, {4, 5, 6, 7}, {0, 1, 5, 4},
		{1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7},
	} {
		m.Faces = append(m.Faces, Face{Idx: idx})
	}
	m.finalize()
	return m
}

func cylMesh(r, h float64, n int) *Mesh {
	hz := h / 2
	m := &Mesh{}
	for ring := 0; ring < 2; ring++ {
		z := -hz
		if ring == 1 {
			z = hz
		}
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(i) / float64(n)
			m.Verts = append(m.Verts, V(r*math.Cos(a), r*math.Sin(a), z))
		}
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Faces = append(m.Faces, Face{Idx: []int{i, j, n + j, n + i}})
	}
	bot := make([]int, n)
	top := make([]int, n)
	for i := 0; i < n; i++ {
		bot[i] = n - 1 - i
		top[i] = n + i
	}
	m.Faces = append(m.Faces, Face{Idx: bot}, Face{Idx: top})
	m.finalize()
	return m
}
