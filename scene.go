package main

import "math"

// Material describes surface response.
type Material struct {
	Albedo  Vec3
	Reflect float64 // probe reflection weight
	Emit    Vec3    // emissive color (linear)
}

// SolidKind enumerates analytic shapes.
type SolidKind int

const (
	SPlane    SolidKind = iota // XZ plane at Y, valid for RMin <= r <= RMax
	SCylinder                  // vertical cylinder, inward or outward facing
	SQuad                      // rectangle: Corner + U,V edges
	SBox                       // axis-aligned box
)

// Solid is one analytic scene object.
type Solid struct {
	Kind SolidKind
	// plane / cylinder
	Y    float64
	RMin float64
	RMax float64
	Rad  float64
	Y0   float64
	Y1   float64
	In   bool // cylinder normal points inward (toward axis)
	// quad
	Corner Vec3
	U      Vec3
	Vv     Vec3
	// box
	Min Vec3
	Max Vec3

	Mat Material
	Tex func(p Vec3, base Vec3) Vec3 // optional albedo modulation
}

// PointLight is a simple punctual light.
type PointLight struct {
	Pos   Vec3
	Color Vec3
}

// Scene holds all geometry and lights.
type Scene struct {
	Solids []Solid
	Lights []PointLight
	Amb    Vec3
}

// Hit is a ray/surface intersection.
type Hit struct {
	T      float64
	P      Vec3
	N      Vec3
	Mat    Material
	Albedo Vec3
}

const eps = 1e-4

// Intersect finds the nearest hit along r, or false.
func (sc *Scene) Intersect(r Ray, tMax float64) (Hit, bool) {
	best := Hit{T: tMax}
	found := false
	for i := range sc.Solids {
		s := &sc.Solids[i]
		t, n, ok := s.intersect(r, best.T)
		if !ok || t < eps || t >= best.T {
			continue
		}
		p := r.At(t)
		albedo := s.Mat.Albedo
		if s.Tex != nil {
			albedo = s.Tex(p, albedo)
		}
		best = Hit{T: t, P: p, N: n, Mat: s.Mat, Albedo: albedo}
		found = true
	}
	return best, found
}

// Occluded reports whether the segment a->b is blocked.
func (sc *Scene) Occluded(a, b Vec3) bool {
	d := b.Sub(a)
	dist := d.Len()
	if dist < eps {
		return false
	}
	r := Ray{a, d.Scale(1 / dist)}
	_, hit := sc.Intersect(r, dist-eps)
	return hit
}

func (s *Solid) intersect(r Ray, tMax float64) (float64, Vec3, bool) {
	switch s.Kind {
	case SPlane:
		return planeHit(s, r)
	case SCylinder:
		return cylHit(s, r)
	case SQuad:
		return quadHit(s, r)
	case SBox:
		return boxHit(s, r, tMax)
	}
	return 0, Vec3{}, false
}

func planeHit(s *Solid, r Ray) (float64, Vec3, bool) {
	if math.Abs(r.Dir.Y) < eps {
		return 0, Vec3{}, false
	}
	t := (s.Y - r.Orig.Y) / r.Dir.Y
	if t < eps {
		return 0, Vec3{}, false
	}
	p := r.At(t)
	rr := math.Hypot(p.X, p.Z)
	if rr < s.RMin || rr > s.RMax {
		return 0, Vec3{}, false
	}
	n := V(0, 1, 0)
	if r.Dir.Y > 0 {
		n = n.Neg()
	}
	return t, n, true
}

func cylHit(s *Solid, r Ray) (float64, Vec3, bool) {
	// Cylinder around the Y axis at origin.
	a := r.Dir.X*r.Dir.X + r.Dir.Z*r.Dir.Z
	if a < eps {
		return 0, Vec3{}, false
	}
	b := 2 * (r.Orig.X*r.Dir.X + r.Orig.Z*r.Dir.Z)
	c := r.Orig.X*r.Orig.X + r.Orig.Z*r.Orig.Z - s.Rad*s.Rad
	disc := b*b - 4*a*c
	if disc < 0 {
		return 0, Vec3{}, false
	}
	sq := math.Sqrt(disc)
	for _, t := range [2]float64{(-b - sq) / (2 * a), (-b + sq) / (2 * a)} {
		if t < eps {
			continue
		}
		p := r.At(t)
		if p.Y < s.Y0 || p.Y > s.Y1 {
			continue
		}
		n := V(p.X, 0, p.Z).Norm()
		if s.In {
			n = n.Neg()
		}
		if n.Dot(r.Dir) > 0 {
			n = n.Neg()
		}
		return t, n, true
	}
	return 0, Vec3{}, false
}

func quadHit(s *Solid, r Ray) (float64, Vec3, bool) {
	n := s.U.Cross(s.Vv).Norm()
	denom := n.Dot(r.Dir)
	if math.Abs(denom) < eps {
		return 0, Vec3{}, false
	}
	t := n.Dot(s.Corner.Sub(r.Orig)) / denom
	if t < eps {
		return 0, Vec3{}, false
	}
	p := r.At(t).Sub(s.Corner)
	uu := s.U.Dot(s.U)
	vv := s.Vv.Dot(s.Vv)
	du := p.Dot(s.U) / uu
	dv := p.Dot(s.Vv) / vv
	if du < 0 || du > 1 || dv < 0 || dv > 1 {
		return 0, Vec3{}, false
	}
	if denom > 0 {
		n = n.Neg()
	}
	return t, n, true
}

func boxHit(s *Solid, r Ray, tMax float64) (float64, Vec3, bool) {
	t0, t1 := 0.0, tMax
	axis := -1
	sign := 1.0
	d := [3]float64{r.Dir.X, r.Dir.Y, r.Dir.Z}
	o := [3]float64{r.Orig.X, r.Orig.Y, r.Orig.Z}
	mn := [3]float64{s.Min.X, s.Min.Y, s.Min.Z}
	mx := [3]float64{s.Max.X, s.Max.Y, s.Max.Z}
	for i := 0; i < 3; i++ {
		if math.Abs(d[i]) < eps {
			if o[i] < mn[i] || o[i] > mx[i] {
				return 0, Vec3{}, false
			}
			continue
		}
		inv := 1 / d[i]
		ta, tb := (mn[i]-o[i])*inv, (mx[i]-o[i])*inv
		sg := -1.0
		if ta > tb {
			ta, tb = tb, ta
			sg = 1.0
		}
		if ta > t0 {
			t0 = ta
			axis = i
			sign = sg
		}
		if tb < t1 {
			t1 = tb
		}
		if t0 > t1 {
			return 0, Vec3{}, false
		}
	}
	if t0 < eps || axis < 0 {
		return 0, Vec3{}, false
	}
	n := Vec3{}
	switch axis {
	case 0:
		n = V(sign, 0, 0)
	case 1:
		n = V(0, sign, 0)
	default:
		n = V(0, 0, sign)
	}
	return t0, n, true
}
