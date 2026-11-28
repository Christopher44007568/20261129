package main

import "math"

type Material int

const (
	MatSkin Material = iota
	MatHair
	MatJacket
	MatJacketDark
	MatShirt
	MatScarf
	MatEyeWhite
	MatIris
	MatMouth
	MatBlush
	MatButton
)

type ShapeKind int

const (
	ShapeEllipsoid ShapeKind = iota
	ShapeCapsule
)

type Shape struct {
	Kind     ShapeKind
	Material Material
	Center   Vec3
	Radii    Vec3
	Rot      Mat3
	A        Vec3
	B        Vec3
	Radius   float64
}

type Hit struct {
	T        float64
	Point    Vec3
	Normal   Vec3
	Material Material
}

func Ellipsoid(center, radii Vec3, material Material) Shape {
	return Shape{
		Kind:     ShapeEllipsoid,
		Material: material,
		Center:   center,
		Radii:    radii,
		Rot:      Mat3{1, 0, 0, 0, 1, 0, 0, 0, 1},
	}
}

func RotatedEllipsoid(center, radii Vec3, rot Mat3, material Material) Shape {
	return Shape{
		Kind:     ShapeEllipsoid,
		Material: material,
		Center:   center,
		Radii:    radii,
		Rot:      rot,
	}
}

func Capsule(a, b Vec3, radius float64, material Material) Shape {
	return Shape{
		Kind:     ShapeCapsule,
		Material: material,
		A:        a,
		B:        b,
		Radius:   radius,
	}
}

func intersectScene(shapes []Shape, origin, dir Vec3) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	found := false
	for i := range shapes {
		t, normal, ok := shapes[i].Intersect(origin, dir)
		if ok && t < best.T {
			found = true
			best.T = t
			best.Point = origin.Add(dir.Mul(t))
			best.Normal = normal
			best.Material = shapes[i].Material
		}
	}
	return best, found
}

func (s Shape) Intersect(origin, dir Vec3) (float64, Vec3, bool) {
	if s.Kind == ShapeCapsule {
		return s.intersectCapsule(origin, dir)
	}
	return s.intersectEllipsoid(origin, dir)
}

func (s Shape) intersectEllipsoid(origin, dir Vec3) (float64, Vec3, bool) {
	o := s.Rot.TransposeMulV(origin.Sub(s.Center))
	d := s.Rot.TransposeMulV(dir)
	ix := 1 / (s.Radii.X * s.Radii.X)
	iy := 1 / (s.Radii.Y * s.Radii.Y)
	iz := 1 / (s.Radii.Z * s.Radii.Z)

	a := d.X*d.X*ix + d.Y*d.Y*iy + d.Z*d.Z*iz
	b := 2 * (o.X*d.X*ix + o.Y*d.Y*iy + o.Z*d.Z*iz)
	c := o.X*o.X*ix + o.Y*o.Y*iy + o.Z*o.Z*iz - 1
	disc := b*b - 4*a*c
	if disc < 0 || a < 1e-14 {
		return 0, Vec3{}, false
	}
	root := math.Sqrt(disc)
	t := (-b - root) / (2 * a)
	if t <= 1e-5 {
		t = (-b + root) / (2 * a)
	}
	if t <= 1e-5 {
		return 0, Vec3{}, false
	}

	p := o.Add(d.Mul(t))
	n := V(p.X*ix, p.Y*iy, p.Z*iz)
	return t, s.Rot.MulV(n).Normalize(), true
}

func (s Shape) intersectCapsule(origin, dir Vec3) (float64, Vec3, bool) {
	a := s.A
	b := s.B
	ba := b.Sub(a)
	oa := origin.Sub(a)
	baba := ba.Dot(ba)
	bard := ba.Dot(dir)
	baoa := ba.Dot(oa)
	rdoa := dir.Dot(oa)
	oaoa := oa.Dot(oa)
	r2 := s.Radius * s.Radius

	bestT := math.Inf(1)
	bestN := Vec3{}
	accept := func(t float64, n Vec3, ok bool) {
		if ok && t > 1e-5 && t < bestT {
			bestT = t
			bestN = n
		}
	}

	qa := baba - bard*bard
	qb := baba*rdoa - baoa*bard
	qc := baba*oaoa - baoa*baoa - r2*baba
	disc := qb*qb - qa*qc
	if qa > 1e-14 && disc >= 0 {
		t := (-qb - math.Sqrt(disc)) / qa
		if t > 1e-5 {
			y := baoa + t*bard
			if y >= 0 && y <= baba {
				p := oa.Add(dir.Mul(t))
				n := p.Sub(ba.Mul(y / baba)).Normalize()
				accept(t, n, true)
			}
		}
	}

	ta, na, oka := raySphere(origin, dir, a, s.Radius)
	if oka {
		p := origin.Add(dir.Mul(ta))
		accept(ta, na, p.Sub(a).Dot(ba) <= 0)
	}
	tb, nb, okb := raySphere(origin, dir, b, s.Radius)
	if okb {
		p := origin.Add(dir.Mul(tb))
		accept(tb, nb, p.Sub(b).Dot(ba) >= 0)
	}
	return bestT, bestN, !math.IsInf(bestT, 1)
}

func raySphere(origin, dir, center Vec3, radius float64) (float64, Vec3, bool) {
	oc := origin.Sub(center)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - radius*radius
	disc := b*b - c
	if disc < 0 {
		return 0, Vec3{}, false
	}
	root := math.Sqrt(disc)
	t := -b - root
	if t <= 1e-5 {
		t = -b + root
	}
	if t <= 1e-5 {
		return 0, Vec3{}, false
	}
	return t, origin.Add(dir.Mul(t)).Sub(center).Normalize(), true
}
