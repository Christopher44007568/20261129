package render

import (
	"math"

	"ferrous/sim"
)

// Sphere binds a simulation snapshot to a placed sphere.
type Sphere struct {
	Center Vec3
	Radius float64
	Yaw    float64 // radians, rotates the shared texture per sphere

	surface *sim.Surface
}

func NewSphere(c Vec3, r, yaw float64, s *sim.Surface) *Sphere {
	return &Sphere{Center: c, Radius: r, Yaw: yaw, surface: s}
}

// Material is the shading-relevant result at one surface point.
type Material struct {
	Albedo    Vec3
	Rough     float64
	Metalness float64
	Normal    Vec3
}

// intersect returns the nearest positive ray-sphere intersection distance.
func (sp *Sphere) intersect(origin, dir Vec3) (float64, bool) {
	oc := origin.Sub(sp.Center)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - sp.Radius*sp.Radius
	disc := b*b - c
	if disc < 0 {
		return 0, false
	}
	sq := math.Sqrt(disc)
	t := -b - sq
	if t < 1e-4 {
		t = -b + sq
	}
	if t < 1e-4 {
		return 0, false
	}
	return t, true
}

// sample maps a world-space hit point to the grid and evaluates the material.
func (sp *Sphere) sample(hit, normal Vec3) Material {
	rel := hit.Sub(sp.Center).Scale(1 / sp.Radius)
	lon := math.Atan2(rel.Z, rel.X)
	lat := math.Asin(clampf(rel.Y, -1, 1))

	u := (lon + math.Pi) / (2 * math.Pi)
	v := (math.Pi/2 - lat) / math.Pi
	u = u - math.Floor(u)
	yawCells := sp.Yaw / (2 * math.Pi) * float64(sp.surface.W)
	gx := int(u*float64(sp.surface.W)+yawCells+float64(sp.surface.W)) % sp.surface.W
	gy := int(clampf(v*float64(sp.surface.H), 0, float64(sp.surface.H-1)))
	smp := sp.surface.SampleAt(gx, gy, 0)

	// Bump mapping: sample neighboring heights and tilt the geometric normal.
	h := func(dx, dy int) float64 {
		x := gx + dx
		y := clampInt(gy+dy, 0, sp.surface.H-1)
		return sp.surface.SampleAt(x, y, 0).Height
	}
	hl, hr := h(-1, 0), h(1, 0)
	hd, hu := h(0, 1), h(0, -1)
	tangent := Vec3{-math.Sin(lon), 0, math.Cos(lon)}
	bitangent := normal.Cross(tangent).Norm()
	const bumpStrength = 0.55
	n := normal.
		Add(tangent.Scale((hl - hr) * bumpStrength)).
		Add(bitangent.Scale((hd - hu) * bumpStrength)).
		Norm()

	return Material{
		Albedo:    Vec3{smp.Albedo.R, smp.Albedo.G, smp.Albedo.B},
		Rough:     smp.Rough,
		Metalness: smp.Metalness,
		Normal:    n,
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
