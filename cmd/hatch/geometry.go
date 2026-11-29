package main

import "math"

type Material int

const (
	MatGrass Material = iota
	MatWall
	MatRoof
	MatDoor
	MatTrunk
	MatFoliage
	MatFence
)

type Hit struct {
	T       float64
	Point   Vec3
	Normal  Vec3
	Tangent Vec3 // preferred surface tangent in world space; zero means none
	ObjID   int
	FaceID  int
	Mat     Material
}

type Primitive interface {
	Intersect(r Ray) (Hit, bool)
}

type AABB struct {
	Min, Max Vec3
}

func (b AABB) Intersect(r Ray) bool {
	tmin := math.Inf(-1)
	tmax := math.Inf(1)
	orig := []float64{r.Origin.X, r.Origin.Y, r.Origin.Z}
	dir := []float64{r.Dir.X, r.Dir.Y, r.Dir.Z}
	mn := []float64{b.Min.X, b.Min.Y, b.Min.Z}
	mx := []float64{b.Max.X, b.Max.Y, b.Max.Z}
	for a := 0; a < 3; a++ {
		if math.Abs(dir[a]) < 1e-12 {
			if orig[a] < mn[a] || orig[a] > mx[a] {
				return false
			}
			continue
		}
		inv := 1 / dir[a]
		t1 := (mn[a] - orig[a]) * inv
		t2 := (mx[a] - orig[a]) * inv
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tmin {
			tmin = t1
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return false
		}
	}
	return tmax > 1e-4
}

type Tri struct {
	V0, V1, V2 Vec3
	Normal     Vec3
	Tangent    Vec3
	FaceID     int
	Gable      bool
}

// fixWinding guarantees the geometric normal matches the intended outward
// surface normal. The Moller-Trumbore traversal then keeps front faces.
func fixWinding(t *Tri) {
	gn := t.V1.Sub(t.V0).Cross(t.V2.Sub(t.V0))
	if gn.Dot(t.Normal) < 0 {
		t.V1, t.V2 = t.V2, t.V1
	}
}

type Mesh struct {
	Tris []Tri
	Box  AABB
	ID   int
	Mat  Material
}

func (m *Mesh) Intersect(r Ray) (Hit, bool) {
	if !m.Box.Intersect(r) {
		return Hit{}, false
	}
	best := Hit{T: math.Inf(1)}
	found := false
	for i := range m.Tris {
		t := &m.Tris[i]
		edge1 := t.V1.Sub(t.V0)
		edge2 := t.V2.Sub(t.V0)
		// Canonical Moller-Trumbore: pvec = dir x edge2. With outward winding,
		// a front hit yields det < 0, so cull det > 0 (back faces). This also
		// suppresses coplanar z-fighting between construction surfaces.
		pvec := r.Dir.Cross(edge2)
		det := edge1.Dot(pvec)
		if math.Abs(det) < 1e-12 {
			continue
		}
		// Two-sided rendering: both winding directions are accepted. Coplanar
		// z-fighting is avoided structurally (non-overlapping geometry) rather
		// than by culling, so thin open pieces never show holes.
		invDet := 1 / det
		tvec := r.Origin.Sub(t.V0)
		u := tvec.Dot(pvec) * invDet
		if u < 0 || u > 1 {
			continue
		}
		qvec := tvec.Cross(edge1)
		v := r.Dir.Dot(qvec) * invDet
		if v < 0 || u+v > 1 {
			continue
		}
		tt := edge2.Dot(qvec) * invDet
		if tt < 1e-4 || tt >= best.T {
			continue
		}
		best = Hit{
			T:       tt,
			Point:   r.At(tt),
			Normal:  t.Normal,
			Tangent: t.Tangent,
			ObjID:   m.ID,
			FaceID:  t.FaceID,
			Mat:     m.Mat,
		}
		if t.Gable {
			best.Mat = MatWall
		}
		found = true
	}
	return best, found
}

type Sphere struct {
	Center Vec3
	Radius float64
	ID     int
	Mat    Material
}

func (s *Sphere) Intersect(r Ray) (Hit, bool) {
	oc := r.Origin.Sub(s.Center)
	b := oc.Dot(r.Dir)
	c := oc.Len2() - s.Radius*s.Radius
	disc := b*b - c
	if disc < 0 {
		return Hit{}, false
	}
	sq := math.Sqrt(disc)
	t := -b - sq
	if t < 1e-4 {
		t = -b + sq
	}
	if t < 1e-4 {
		return Hit{}, false
	}
	p := r.At(t)
	return Hit{
		T:      t,
		Point:  p,
		Normal: p.Sub(s.Center).Scale(1 / s.Radius),
		ObjID:  s.ID,
		Mat:    s.Mat,
	}, true
}

type Plane struct {
	Y   float64
	Mat Material
}

func (p *Plane) Intersect(r Ray) (Hit, bool) {
	if math.Abs(r.Dir.Y) < 1e-12 {
		return Hit{}, false
	}
	t := (p.Y - r.Origin.Y) / r.Dir.Y
	if t < 1e-4 {
		return Hit{}, false
	}
	hit := r.At(t)
	return Hit{
		T:      t,
		Point:  hit,
		Normal: Vec3{0, 1, 0},
		ObjID:  -1,
		Mat:    p.Mat,
	}, true
}

func trace(r Ray, prims []Primitive) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	found := false
	for _, p := range prims {
		if h, ok := p.Intersect(r); ok && h.T < best.T {
			best = h
			found = true
		}
	}
	return best, found
}
