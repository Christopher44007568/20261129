package geom

import (
	"encoding/json"
	"math"
)

// Plane uses the inward half-space Dot(Normal, p)+Offset >= 0.
type Plane struct {
	Normal Vec3
	Offset float64
	Name   string
}

func PlaneThrough(point, normal Vec3, name string) Plane {
	n := normal.Normalized()
	return Plane{Normal: n, Offset: -Dot(n, point), Name: name}
}

func (p Plane) Distance(point Vec3) float64 {
	return Dot(p.Normal, point) + p.Offset
}

func (p Plane) Flipped() Plane {
	return Plane{Normal: p.Normal.Mul(-1), Offset: -p.Offset, Name: p.Name}
}

// Region describes an AABB relative to a convex frustum.
type Region int

const (
	Outside Region = iota
	Boundary
	Inside
)

func (r Region) String() string {
	switch r {
	case Inside:
		return "inside"
	case Boundary:
		return "boundary"
	default:
		return "outside"
	}
}

func (r Region) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

type Frustum struct {
	Planes []Plane
}

func (f Frustum) WithPlanes(extra ...Plane) Frustum {
	planes := make([]Plane, 0, len(f.Planes)+len(extra))
	planes = append(planes, f.Planes...)
	planes = append(planes, extra...)
	return Frustum{Planes: planes}
}

func (f Frustum) Contains(point Vec3, epsilon float64) bool {
	for _, plane := range f.Planes {
		if plane.Distance(point) < -epsilon {
			return false
		}
	}
	return true
}

// ClassifyAABB uses support points, so a touching edge or corner is Boundary
// and is deliberately retained by visibility queries.
func (f Frustum) ClassifyAABB(box AABB) Region {
	const epsilon = 1e-8
	crossing := false
	for _, plane := range f.Planes {
		minDistance := math.Inf(1)
		maxDistance := math.Inf(-1)
		for _, x := range [2]float64{box.Min.X, box.Max.X} {
			for _, y := range [2]float64{box.Min.Y, box.Max.Y} {
				for _, z := range [2]float64{box.Min.Z, box.Max.Z} {
					d := plane.Distance(Vec3{X: x, Y: y, Z: z})
					minDistance = math.Min(minDistance, d)
					maxDistance = math.Max(maxDistance, d)
				}
			}
		}
		if maxDistance < -epsilon {
			return Outside
		}
		if minDistance < -epsilon {
			crossing = true
		}
	}
	if crossing {
		return Boundary
	}
	return Inside
}

func (f Frustum) IntersectsAABB(box AABB) bool {
	return f.ClassifyAABB(box) != Outside
}
