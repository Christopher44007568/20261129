package cull

import "math"

// FrustumClass describes how a bounded object relates to the six planes.
type FrustumClass int

const (
	FrustumOutside FrustumClass = iota
	FrustumIntersecting
	FrustumInside
)

func (c FrustumClass) String() string {
	switch c {
	case FrustumIntersecting:
		return "intersecting"
	case FrustumInside:
		return "inside"
	default:
		return "outside"
	}
}

// GrazingMargin controls the conservative "edge" treatment. Any AABB that
// comes this close to a plane is forced through the per-instance recheck.
const GrazingMargin = 1e-6

// ClassifyAABB returns:
//   - outside       if at least one plane separates the whole box;
//   - inside        if every vertex region is strictly beyond the margin;
//   - intersecting  for every grazing case, so callers conservatively recheck.
func ClassifyAABB(box BBox, frustum Frustum) FrustumClass {
	allInside := true
	center := box.Center()
	extents := box.Extents()
	for _, plane := range frustum {
		projectedRadius := math.Abs(extents.X*plane.N.X) +
			math.Abs(extents.Y*plane.N.Y) +
			math.Abs(extents.Z*plane.N.Z)
		distance := plane.Distance(center)
		if distance+projectedRadius < 0 {
			return FrustumOutside
		}
		if distance-projectedRadius <= GrazingMargin {
			allInside = false
		}
	}
	if allInside {
		return FrustumInside
	}
	return FrustumIntersecting
}

// SphereInside reports whether a sphere is completely inside the frustum.
// It is only used for the independent per-instance reference test.
func SphereInside(center Vec3, radius float64, frustum Frustum) bool {
	for _, plane := range frustum {
		if plane.Distance(center)+radius < 0 {
			return false
		}
	}
	return true
}

// NormalCone summarizes a set of outward normals by an axis and a half angle.
type NormalCone struct {
	Axis      Vec3
	HalfAngle float64
}

// BuildNormalCone derives the tightest enclosing cone for the normals. The
// widest angular deviation is measured relative to the mean direction.
func BuildNormalCone(normals []Vec3) NormalCone {
	var sum Vec3
	for _, normal := range normals {
		sum = sum.Add(normal)
	}
	axis := sum.Normalized()
	worst := 0.0
	for _, normal := range normals {
		cosAngle := clamp(axis.Dot(normal), -1, 1)
		if angle := math.Acos(cosAngle); angle > worst {
			worst = angle
		}
	}
	return NormalCone{Axis: axis, HalfAngle: worst}
}

// InstanceBackfacing applies the per-instance cone test. The instance patch
// spans PatchHalfAngle, and the cluster position spread contributes another
// angular term at the cluster level; callers pass the combined bound.
func InstanceBackfacing(normal, viewDir Vec3, patchHalfAngle float64) bool {
	cosBound := math.Cos(math.Pi/2 + patchHalfAngle)
	return normal.Dot(viewDir) < cosBound
}

// ClusterBackfacing is the conservative cluster cone test. The position term
// asin(radius/distance) accounts for the changing view direction across the
// cluster's bounding sphere. A true result means every member is back-facing.
func ClusterBackfacing(cone NormalCone, clusterCenter, eye Vec3, clusterRadius, patchHalfAngle float64) bool {
	viewDir := eye.Sub(clusterCenter)
	distance := viewDir.Length()
	if distance <= clusterRadius {
		return false
	}
	viewDir = viewDir.Scale(1 / distance)
	positionTerm := math.Asin(clamp(clusterRadius/distance, -1, 1))
	totalAngle := cone.HalfAngle + patchHalfAngle + positionTerm
	if totalAngle >= math.Pi/2 {
		return false
	}
	cosBound := math.Cos(math.Pi/2 + totalAngle)
	return cone.Axis.Dot(viewDir) < cosBound
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
