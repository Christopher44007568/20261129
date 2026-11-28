package main

import "math"

const (
	cameraElevation = 13.0 * math.Pi / 180.0
	cameraRadiusMax = 0.66
)

type Scene struct {
	Profile *Profile
	Cracks  *CrackNetwork
	SinE    float64
	CosE    float64
}

type SurfaceHit struct {
	Valid  bool
	Point  Vec3
	Normal Vec3
	Theta  float64
	Y      float64
	T      float64
}

func NewScene(cracks *CrackNetwork) *Scene {
	return &Scene{
		Profile: cracks.Profile,
		Cracks:  cracks,
		SinE:    math.Sin(cameraElevation),
		CosE:    math.Cos(cameraElevation),
	}
}

func (s *Scene) rayForScreen(u, v float64) (Vec3, Vec3) {
	origin := Vec3{X: u, Y: v / s.CosE, Z: 0}
	dir := Vec3{X: 0, Y: -s.SinE, Z: -s.CosE}
	return origin, dir
}

// traceBody finds the first intersection with the outside of the lathe body.
// The profile is sampled coarsely and then bisected, which is stable at the
// silhouette where the ray is nearly tangent to the surface.
func (s *Scene) traceBody(u, v float64) SurfaceHit {
	o, d := s.rayForScreen(u, v)
	const tStart = -1.02
	const tEnd = 1.02
	const steps = 176

	prevT := tStart
	prevF := s.bodyField(o, d, prevT)
	rootA, rootB := 0.0, 0.0
	found := false
	for i := 1; i <= steps; i++ {
		t := tStart + (tEnd-tStart)*float64(i)/steps
		f := s.bodyField(o, d, t)
		if prevF > 0 && f <= 0 {
			rootA, rootB = prevT, t
			found = true
			break
		}
		prevT, prevF = t, f
	}
	if !found {
		return SurfaceHit{}
	}
	for i := 0; i < 17; i++ {
		mid := 0.5 * (rootA + rootB)
		if s.bodyField(o, d, mid) > 0 {
			rootA = mid
		} else {
			rootB = mid
		}
	}
	t := 0.5 * (rootA + rootB)
	p := o.Add(d.Mul(t))
	theta := math.Atan2(p.X, p.Z)
	normal := surfaceNormal(theta, p.Y, s.Profile)
	return SurfaceHit{
		Valid:  true,
		Point:  p,
		Normal: normal,
		Theta:  theta,
		Y:      p.Y,
		T:      t,
	}
}

func (s *Scene) bodyField(o, d Vec3, t float64) float64 {
	y := o.Y + d.Y*t
	if y < 0 || y > s.Profile.Height-1e-5 {
		return 1e9
	}
	z := o.Z + d.Z*t
	rho := math.Hypot(o.X, z)
	return rho - s.Profile.Radius(y)
}

func (s *Scene) traceTop(u, v float64) (SurfaceHit, bool) {
	o, d := s.rayForScreen(u, v)
	t := (o.Y - s.Profile.Height) / s.SinE
	p := o.Add(d.Mul(t))
	rho := math.Hypot(p.X, p.Z)
	outer := s.Profile.Radius(s.Profile.Height)
	if rho > outer || t < -1.1 || t > 1.1 {
		return SurfaceHit{}, false
	}
	theta := math.Atan2(p.X, p.Z)
	normal := Vec3{X: -p.X / math.Max(rho, 1e-8) * 0.22, Y: 1, Z: -p.Z / math.Max(rho, 1e-8) * 0.22}.Unit()
	return SurfaceHit{
		Valid:  true,
		Point:  p,
		Normal: normal,
		Theta:  theta,
		Y:      s.Profile.Height,
		T:      t,
	}, true
}
