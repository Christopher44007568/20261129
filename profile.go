package main

import "math"

type ProfilePoint struct {
	Y, R float64
}

// The profile is a monotone cubic Hermite curve through the outer silhouette
// control points. PCHIP tangents keep the belly and lip free of overshoot.
var vasePoints = []ProfilePoint{
	{0.000, 0.355},
	{0.045, 0.382},
	{0.110, 0.372},
	{0.190, 0.423},
	{0.360, 0.535},
	{0.610, 0.632},
	{0.840, 0.650},
	{1.040, 0.615},
	{1.220, 0.540},
	{1.370, 0.446},
	{1.490, 0.355},
	{1.580, 0.292},
	{1.700, 0.262},
	{1.820, 0.277},
	{1.950, 0.318},
	{2.070, 0.370},
	{2.160, 0.405},
	{2.180, 0.410},
}

type Profile struct {
	Points []ProfilePoint
	Slopes []float64
	Height float64
}

func NewProfile() *Profile {
	n := len(vasePoints)
	slopes := make([]float64, n)
	delta := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		delta[i] = (vasePoints[i+1].R - vasePoints[i].R) /
			(vasePoints[i+1].Y - vasePoints[i].Y)
	}

	slopes[0] = endpointSlope(delta[0], delta[1])
	slopes[n-1] = endpointSlope(delta[n-2], delta[n-3])
	for i := 1; i < n-1; i++ {
		if delta[i-1]*delta[i] <= 0 {
			slopes[i] = 0
			continue
		}
		w1 := 2*(vasePoints[i+1].Y-vasePoints[i].Y) + (vasePoints[i].Y - vasePoints[i-1].Y)
		w2 := (vasePoints[i+1].Y - vasePoints[i].Y) + 2*(vasePoints[i].Y-vasePoints[i-1].Y)
		slopes[i] = (w1 + w2) / (w1/delta[i-1] + w2/delta[i])
	}

	return &Profile{
		Points: vasePoints,
		Slopes: slopes,
		Height: vasePoints[n-1].Y,
	}
}

func endpointSlope(d0, d1 float64) float64 {
	s := ((2*d0-d1)*d0 + d0*d1) / (d0 + d1)
	if d0*d1 <= 0 {
		return 0
	}
	return s
}

// At returns radius r(y), dr/dy, and d2r/dy2.
func (p *Profile) At(y float64) (float64, float64, float64) {
	if y <= p.Points[0].Y {
		return p.Points[0].R, p.Slopes[0], 0
	}
	last := len(p.Points) - 1
	if y >= p.Points[last].Y {
		return p.Points[last].R, p.Slopes[last], 0
	}

	lo, hi := 0, last
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if p.Points[mid].Y <= y {
			lo = mid
		} else {
			hi = mid
		}
	}

	a, b := p.Points[lo], p.Points[hi]
	h := b.Y - a.Y
	t := (y - a.Y) / h
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	m0 := p.Slopes[lo] * h
	m1 := p.Slopes[hi] * h
	r := h00*a.R + h10*m0 + h01*b.R + h11*m1

	dh00 := 6*t2 - 6*t
	dh10 := 3*t2 - 4*t + 1
	dh01 := -6*t2 + 6*t
	dh11 := 3*t2 - 2*t
	dr := (dh00*a.R + dh10*m0 + dh01*b.R + dh11*m1) / h

	d2h00 := 12*t - 6
	d2h10 := 6*t - 4
	d2h01 := -12*t + 6
	d2h11 := 6*t - 2
	d2r := (d2h00*a.R + d2h10*m0 + d2h01*b.R + d2h11*m1) / (h * h)
	return r, dr, d2r
}

func (p *Profile) Radius(y float64) float64 {
	r, _, _ := p.At(y)
	return r
}

func (p *Profile) Slope(y float64) float64 {
	_, dr, _ := p.At(y)
	return dr
}

func (p *Profile) TopInnerRadius() float64 {
	return p.Radius(p.Height) - 0.027
}

func surfacePoint(theta, y, radius float64) Vec3 {
	return Vec3{
		X: radius * math.Sin(theta),
		Y: y,
		Z: radius * math.Cos(theta),
	}
}

func surfaceNormal(theta, y float64, profile *Profile) Vec3 {
	r, dr, _ := profile.At(y)
	_ = r
	inv := 1 / math.Sqrt(1+dr*dr)
	return Vec3{
		X: math.Sin(theta) * inv,
		Y: -dr * inv,
		Z: math.Cos(theta) * inv,
	}
}
