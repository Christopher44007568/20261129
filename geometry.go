package main

import "math"

const epsilon = 1e-4

// Ray is an origin plus a unit direction.
type Ray struct {
	Origin Vec3
	Dir    Vec3
}

func (r Ray) At(t float64) Vec3 { return r.Origin.Add(r.Dir.Scale(t)) }

// Object is anything a ray can intersect.
type Object interface {
	Intersect(r Ray, h *Hit) bool
}

// Hit records one surface intersection.
type Hit struct {
	T        float64
	Point    Vec3
	Normal   Vec3 // outward geometric normal of the surface
	Interior *Medium
	Opaque   bool
	Tint     Vec3 // reflection tint for opaque inclusions
}

// Plane describes a convex half-space Normal·p <= Offset.
type Plane struct {
	Normal Vec3
	Offset float64
}

// Polyhedron is the intersection of convex half-spaces (a faceted gem).
type Polyhedron struct {
	Planes   []Plane
	Interior *Medium
}

func (p *Polyhedron) Intersect(r Ray, h *Hit) bool {
	tNear, tFar := math.Inf(-1), math.Inf(1)
	idxNear := -1
	for i, pl := range p.Planes {
		denom := pl.Normal.Dot(r.Dir)
		numer := pl.Offset - pl.Normal.Dot(r.Origin)
		if math.Abs(denom) < 1e-12 {
			if numer < 0 {
				return false
			}
			continue
		}
		t := numer / denom
		if denom < 0 {
			if t > tNear {
				tNear, idxNear = t, i
			}
		} else if t < tFar {
			tFar = t
		}
	}
	if tNear >= tFar || tFar < epsilon || idxNear < 0 {
		return false
	}
	if tNear >= epsilon {
		h.T, h.Normal = tNear, p.Planes[idxNear].Normal
	} else {
		// Ray starts inside the solid: return the exit plane.
		h.T, h.Normal = tFar, p.Planes[idxNear].Normal
		for _, pl := range p.Planes {
			denom := pl.Normal.Dot(r.Dir)
			if denom <= 1e-12 {
				continue
			}
			t := (pl.Offset - pl.Normal.Dot(r.Origin)) / denom
			if math.Abs(t-h.T) < 1e-9 {
				h.Normal = pl.Normal
				break
			}
		}
	}
	h.Point = r.At(h.T)
	h.Interior = p.Interior
	h.Opaque = false
	return true
}

// Ellipsoid is a scaled, Y-rotated sphere: liquid/gas inclusions and
// miniature crystals. The interior medium drives refraction at its skin.
type Ellipsoid struct {
	Center   Vec3
	Radius   Vec3 // semi-axes in local space
	Spin     float64
	Interior *Medium
	Tint     Vec3
	Opaque   bool
}

// toLocal maps a world vector into the unscaled unit-sphere frame.
func (e *Ellipsoid) toLocal(v Vec3) Vec3 {
	c, s := math.Cos(-e.Spin), math.Sin(-e.Spin)
	d := v.Sub(e.Center)
	// Inverse Y-rotation: [c 0 s; 0 1 0; -s 0 c].
	x := c*d.X + s*d.Z
	z := -s*d.X + c*d.Z
	return Vec3{x / e.Radius.X, d.Y / e.Radius.Y, z / e.Radius.Z}
}

// toLocalDir maps a world direction (no translation) into the scaled
// unit-sphere frame. With a unit world input, solving the quadratic in
// this frame returns the true world-space hit distance.
func (e *Ellipsoid) toLocalDir(v Vec3) Vec3 {
	c, s := math.Cos(-e.Spin), math.Sin(-e.Spin)
	x := c*v.X + s*v.Z
	z := -s*v.X + c*v.Z
	return Vec3{x / e.Radius.X, v.Y / e.Radius.Y, z / e.Radius.Z}
}

func (e *Ellipsoid) Intersect(r Ray, h *Hit) bool {
	lo := e.toLocal(r.Origin)
	ld := e.toLocalDir(r.Dir)
	// |ld| is not 1 in general (the world unit direction is scaled by
	// 1/radius). Solving a*t^2+b*t+c with a=|ld|^2 keeps the root t in
	// world distance units, so it is directly comparable to other hits.
	b := lo.Dot(ld)
	c := lo.Dot(lo) - 1
	a := ld.Dot(ld)
	disc := b*b - a*c
	if disc < 0 {
		return false
	}
	sq := math.Sqrt(disc)
	t1, t2 := (-b-sq)/a, (-b+sq)/a
	t := math.Inf(1)
	if t1 > epsilon {
		t = t1
	} else if t2 > epsilon {
		t = t2
	} else {
		return false
	}
	h.T, h.Point = t, r.At(t)

	// World normal = inverse-transpose(M) applied to the local normal.
	localN := lo.Add(ld.Scale(t)).Norm()
	cs, sn := math.Cos(e.Spin), math.Sin(e.Spin)
	nx := localN.X / e.Radius.X
	ny := localN.Y / e.Radius.Y
	nz := localN.Z / e.Radius.Z
	h.Normal = Vec3{cs*nx + sn*nz, ny, -sn*nx + cs*nz}.Norm()
	h.Interior, h.Opaque, h.Tint = e.Interior, e.Opaque, e.Tint
	return true
}

// Ground is an infinite matte-ish reflective backdrop plane. It supplies
// the coloured bounce light that keeps transmitted colour visible while
// staying darker than the gem's internal highlights.
type Ground struct {
	Y     float64
	Color Vec3
}

func (g *Ground) Intersect(r Ray, h *Hit) bool {
	if math.Abs(r.Dir.Y) < 1e-12 {
		return false
	}
	t := (g.Y - r.Origin.Y) / r.Dir.Y
	if t <= epsilon {
		return false
	}
	h.T = t
	h.Point = r.At(t)
	h.Normal = Vec3{0, 1, 0}
	h.Opaque = true
	h.Tint = g.Color
	return true
}
