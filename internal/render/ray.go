package render

import (
	"math"

	"fabricball/internal/vec3"
)

type Ray struct {
	Origin    vec3.V
	Direction vec3.V
}

type Sphere struct {
	Center vec3.V
	Radius float64
}

type Hit struct {
	Point  vec3.V
	Normal vec3.V
	T      float64
}

func (s Sphere) Intersect(r Ray) (Hit, bool) {
	oc := vec3.Sub(r.Origin, s.Center)
	a := vec3.Dot(r.Direction, r.Direction)
	b := 2 * vec3.Dot(oc, r.Direction)
	c := vec3.Dot(oc, oc) - s.Radius*s.Radius
	disc := b*b - 4*a*c
	if disc < 0 {
		return Hit{}, false
	}
	root := math.Sqrt(disc)
	t := (-b - root) / (2 * a)
	if t < 1e-5 {
		t = (-b + root) / (2 * a)
	}
	if t < 1e-5 {
		return Hit{}, false
	}
	point := vec3.Add(r.Origin, vec3.Scale(r.Direction, t))
	normal := vec3.Normalize(vec3.Sub(point, s.Center))
	return Hit{Point: point, Normal: normal, T: t}, true
}

type Plane struct {
	Point  vec3.V
	Normal vec3.V
}

func (p Plane) Intersect(r Ray) (float64, bool) {
	denom := vec3.Dot(r.Direction, p.Normal)
	if math.Abs(denom) < 1e-6 {
		return 0, false
	}
	t := vec3.Dot(vec3.Sub(p.Point, r.Origin), p.Normal) / denom
	if t < 1e-4 {
		return 0, false
	}
	return t, true
}
