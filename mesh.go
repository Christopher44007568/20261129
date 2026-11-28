package impostor

import "math"

type Material struct {
	Base       Color
	Roughness  float64
	Metallic   float64
	Specular   float64
	Emissive   Color
	MaterialID uint8
}

type Vertex struct {
	P Vec3
	N Vec3
}

type Triangle struct {
	A, B, C Vertex
	Mat     Material
}

type Mesh struct {
	Tris []Triangle
	Min  Vec3
	Max  Vec3
}

func NewMesh() *Mesh {
	return &Mesh{
		Min: V3(math.Inf(1), math.Inf(1), math.Inf(1)),
		Max: V3(math.Inf(-1), math.Inf(-1), math.Inf(-1)),
	}
}

func (m *Mesh) grow(p Vec3) {
	m.Min.X = math.Min(m.Min.X, p.X)
	m.Min.Y = math.Min(m.Min.Y, p.Y)
	m.Min.Z = math.Min(m.Min.Z, p.Z)
	m.Max.X = math.Max(m.Max.X, p.X)
	m.Max.Y = math.Max(m.Max.Y, p.Y)
	m.Max.Z = math.Max(m.Max.Z, p.Z)
}

func (m *Mesh) AddTri(a, b, c Vertex, mat Material) {
	m.Tris = append(m.Tris, Triangle{A: a, B: b, C: c, Mat: mat})
	m.grow(a.P)
	m.grow(b.P)
	m.grow(c.P)
}

func (m *Mesh) AddQuad(a, b, c, d Vertex, mat Material) {
	m.AddTri(a, b, c, mat)
	m.AddTri(a, c, d, mat)
}

func faceVertices(center Vec3, u, v Vec3, hu, hv float64, n Vec3) [4]Vertex {
	p := func(su, sv float64) Vertex {
		return Vertex{P: center.Add(u.Mul(su * hu)).Add(v.Mul(sv * hv)), N: n}
	}
	return [4]Vertex{p(-1, -1), p(1, -1), p(1, 1), p(-1, 1)}
}

func (m *Mesh) AddBox(center, half Vec3, mat Material) {
	axes := [3]Vec3{V3(1, 0, 0), V3(0, 1, 0), V3(0, 0, 1)}
	signs := [6]float64{-1, 1, -1, 1, -1, 1}
	for axis := 0; axis < 3; axis++ {
		uAxis := (axis + 1) % 3
		vAxis := (axis + 2) % 3
		hu := [3]float64{half.X, half.Y, half.Z}[uAxis]
		hv := [3]float64{half.X, half.Y, half.Z}[vAxis]
		for side := 0; side < 2; side++ {
			s := signs[axis*2+side]
			n := axes[axis].Mul(s)
			c := center.Add(axes[axis].Mul(s * [3]float64{half.X, half.Y, half.Z}[axis]))
			q := faceVertices(c, axes[uAxis], axes[vAxis], hu, hv, n)
			if s > 0 {
				m.AddQuad(q[0], q[1], q[2], q[3], mat)
			} else {
				m.AddQuad(q[0], q[3], q[2], q[1], mat)
			}
		}
	}
}

func basisForAxis(axis Vec3) (Vec3, Vec3) {
	n := axis.Normalize()
	helper := V3(0, 1, 0)
	if math.Abs(n.Dot(helper)) > 0.9 {
		helper = V3(1, 0, 0)
	}
	u := n.Cross(helper).Normalize()
	v := n.Cross(u).Normalize()
	return u, v
}

func (m *Mesh) AddCylinder(center Vec3, axis Vec3, radius, length float64, segments int, smooth bool, mat Material) {
	if segments < 3 {
		segments = 3
	}
	n := axis.Normalize()
	u, v := basisForAxis(n)
	a := center.Sub(n.Mul(length * 0.5))
	b := center.Add(n.Mul(length * 0.5))

	ring := func(center Vec3, normal Vec3, idx int) Vertex {
		t := 2 * math.Pi * float64(idx) / float64(segments)
		dir := u.Mul(math.Cos(t)).Add(v.Mul(math.Sin(t)))
		pn := dir
		if !smooth {
			pn = normal
		}
		return Vertex{P: center.Add(dir.Mul(radius)), N: pn}
	}

	for i := 0; i < segments; i++ {
		j := (i + 1) % segments
		a0, a1 := ring(a, n.Mul(-1), i), ring(a, n.Mul(-1), j)
		b0, b1 := ring(b, n, i), ring(b, n, j)
		m.AddQuad(a0, a1, b1, b0, mat)

		ca := Vertex{P: a, N: n.Mul(-1)}
		cb := Vertex{P: b, N: n}
		m.AddTri(ca, a0, a1, mat)
		m.AddTri(cb, b1, b0, mat)
	}
}

func (m *Mesh) AddCylinderBetween(a, b Vec3, radius float64, segments int, smooth bool, mat Material) {
	axis := b.Sub(a)
	if axis.Len() < 1e-9 {
		return
	}
	m.AddCylinder(a.Add(b).Mul(0.5), axis, radius, axis.Len(), segments, smooth, mat)
}

func (m *Mesh) AddTorus(center, axis Vec3, majorR, minorR float64, majorSeg, minorSeg int, mat Material) {
	if majorSeg < 3 {
		majorSeg = 3
	}
	if minorSeg < 3 {
		minorSeg = 3
	}
	n := axis.Normalize()
	u, v := basisForAxis(n)
	point := func(i, j int) Vertex {
		a := 2 * math.Pi * float64(i) / float64(majorSeg)
		b := 2 * math.Pi * float64(j) / float64(minorSeg)
		radial := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		pos := center.Add(radial.Mul(majorR)).Add(radial.Mul(math.Cos(b) * minorR)).Add(n.Mul(math.Sin(b) * minorR))
		normal := radial.Mul(math.Cos(b)).Add(n.Mul(math.Sin(b))).Normalize()
		return Vertex{P: pos, N: normal}
	}
	for i := 0; i < majorSeg; i++ {
		for j := 0; j < minorSeg; j++ {
			i2, j2 := (i+1)%majorSeg, (j+1)%minorSeg
			m.AddQuad(point(i, j), point(i2, j), point(i2, j2), point(i, j2), mat)
		}
	}
}

func (m *Mesh) AddSphere(center, radii Vec3, segments, rings int, mat Material) {
	if segments < 3 {
		segments = 3
	}
	if rings < 2 {
		rings = 2
	}
	point := func(i, j int) Vertex {
		lon := 2 * math.Pi * float64(i) / float64(segments)
		lat := -0.5*math.Pi + math.Pi*float64(j)/float64(rings)
		d := V3(math.Cos(lat)*math.Cos(lon), math.Sin(lat), math.Cos(lat)*math.Sin(lon))
		p := center.Add(V3(d.X*radii.X, d.Y*radii.Y, d.Z*radii.Z))
		n := V3(d.X/radii.X, d.Y/radii.Y, d.Z/radii.Z).Normalize()
		return Vertex{P: p, N: n}
	}
	for j := 0; j < rings; j++ {
		for i := 0; i < segments; i++ {
			i2 := (i + 1) % segments
			m.AddQuad(point(i, j), point(i, j+1), point(i2, j+1), point(i2, j), mat)
		}
	}
}
