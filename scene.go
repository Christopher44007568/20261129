package hatchlab

import "math"

type Scene interface {
	Name() string
	Camera() Camera
	SDF(p Vec3) float64
	Normal(p Vec3) Vec3
	Frame(p Vec3) HatchFrame
	Style() HatchStyle
	Darkness(p, n, view Vec3) float64
}

func crossLines(period, width float64) HatchStyle {
	return HatchStyle{
		Lines: []HatchLine{
			{Angle: 0.57, Period: period, Width: width, GateLow: 0.05, GateHigh: 0.31, Weight: 0.56},
			{Angle: 1.61, Period: period * 1.08, Width: width * 0.96, GateLow: 0.28, GateHigh: 0.59, Weight: 0.68},
			{Angle: 2.60, Period: period * 0.93, Width: width * 0.90, GateLow: 0.53, GateHigh: 0.86, Weight: 0.78},
		},
		MaxInk:    0.86,
		PaperWash: 0.14,
	}
}

func litDarkness(n, view, key Vec3, ambient float64) float64 {
	key = key.Normalize()
	lambert := math.Max(0, n.Dot(key))
	fill := math.Max(0, n.Dot(V(-key.X, 0.2, -key.Z).Normalize()))
	fresnel := math.Pow(1-math.Abs(n.Dot(view)), 2.2)
	tone := ambient + 0.74*lambert + 0.10*fill - 0.10*fresnel
	return clamp(1-tone, 0, 1)
}

type Sphere struct {
	Center Vec3
	Radius float64
	Cam    Camera
}

func (s *Sphere) Name() string   { return "sphere" }
func (s *Sphere) Camera() Camera { return s.Cam }
func (s *Sphere) SDF(p Vec3) float64 {
	return p.Sub(s.Center).Length() - s.Radius
}
func (s *Sphere) Normal(p Vec3) Vec3 {
	return p.Sub(s.Center).Normalize()
}
func (s *Sphere) Frame(p Vec3) HatchFrame {
	return HatchFrame{U: V(1, 0, 0), V: V(0, 1, 0), UOffset: 0.13, VOffset: -0.07}
}
func (s *Sphere) Style() HatchStyle { return crossLines(0.108, 0.0065) }
func (s *Sphere) Darkness(p, n, view Vec3) float64 {
	return litDarkness(n, view, V(-0.58, 0.66, 0.52), 0.20)
}

type Cloth struct {
	Cam Camera
}

func (c *Cloth) height(x, z float64) float64 {
	return 0.14*math.Sin(2.8*x+0.5) +
		0.085*math.Sin(4.7*x-1.2*z+0.3) +
		0.055*math.Cos(2.0*z-0.4*x-0.8)
}

func (c *Cloth) gradient(x, z float64) (float64, float64) {
	dx := 0.14*2.8*math.Cos(2.8*x+0.5) +
		0.085*4.7*math.Cos(4.7*x-1.2*z+0.3) +
		0.055*0.4*math.Sin(2.0*z-0.4*x-0.8)
	dz := -0.085*1.2*math.Cos(4.7*x-1.2*z+0.3) -
		0.055*2.0*math.Sin(2.0*z-0.4*x-0.8)
	return dx, dz
}

func (c *Cloth) Name() string   { return "cloth" }
func (c *Cloth) Camera() Camera { return c.Cam }
func (c *Cloth) SDF(p Vec3) float64 {
	dx, dz := c.gradient(p.X, p.Z)
	return (p.Y - c.height(p.X, p.Z)) / math.Sqrt(1+dx*dx+dz*dz)
}
func (c *Cloth) Normal(p Vec3) Vec3 {
	dx, dz := c.gradient(p.X, p.Z)
	return V(-dx, 1, -dz).Normalize()
}
func (c *Cloth) Frame(p Vec3) HatchFrame {
	return HatchFrame{U: V(1, 0, 0), V: V(0, 0, 1), UOffset: -0.11, VOffset: 0.09}
}
func (c *Cloth) Style() HatchStyle { return crossLines(0.108, 0.0058) }
func (c *Cloth) Darkness(p, n, view Vec3) float64 {
	d := litDarkness(n, view, V(-0.52, 0.70, 0.48), 0.18)
	trough := smoothstep(0.13, -0.12, c.height(p.X, p.Z))
	return clamp(d+0.12*trough, 0, 1)
}

type Plate struct {
	Cam   Camera
	Angle float64
	Tilt  float64
}

func (p *Plate) rotate(v Vec3) Vec3 {
	ct, st := math.Cos(p.Tilt), math.Sin(p.Tilt)
	v = V(v.X, v.Y*ct-v.Z*st, v.Y*st+v.Z*ct)
	ca, sa := math.Cos(p.Angle), math.Sin(p.Angle)
	return V(v.X*ca+v.Z*sa, v.Y, -v.X*sa+v.Z*ca)
}

func (p *Plate) unrotate(v Vec3) Vec3 {
	ca, sa := math.Cos(p.Angle), math.Sin(p.Angle)
	v = V(v.X*ca-v.Z*sa, v.Y, v.X*sa+v.Z*ca)
	ct, st := math.Cos(p.Tilt), math.Sin(p.Tilt)
	return V(v.X, v.Y*ct+v.Z*st, -v.Y*st+v.Z*ct)
}

func roundRect2D(x, y, hx, hy, r float64) float64 {
	qx := math.Abs(x) - hx + r
	qy := math.Abs(y) - hy + r
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) +
		math.Min(math.Max(qx, qy), 0) - r
}

func (p *Plate) wave(x, y float64) float64 {
	return 0.085*math.Sin(1.65*x+0.4)*math.Cos(1.15*y-0.3) +
		0.026*math.Sin(3.1*x-1.7*y)
}

func (p *Plate) localSDF(q Vec3) float64 {
	w := p.wave(q.X, q.Y)
	sheet := math.Abs(q.Z-w) - 0.042
	rect := roundRect2D(q.X, q.Y, 1.38, 0.92, 0.14)
	return math.Max(sheet, rect)
}

func (p *Plate) Name() string   { return "plate" }
func (p *Plate) Camera() Camera { return p.Cam }
func (p *Plate) SDF(pos Vec3) float64 {
	return p.localSDF(p.unrotate(pos))
}
func (p *Plate) Normal(pos Vec3) Vec3 {
	const e = 0.0012
	dx := p.SDF(pos.Add(V(e, 0, 0))) - p.SDF(pos.Sub(V(e, 0, 0)))
	dy := p.SDF(pos.Add(V(0, e, 0))) - p.SDF(pos.Sub(V(0, e, 0)))
	dz := p.SDF(pos.Add(V(0, 0, e))) - p.SDF(pos.Sub(V(0, 0, e)))
	return V(dx, dy, dz).Normalize()
}
func (p *Plate) Frame(pos Vec3) HatchFrame {
	return HatchFrame{
		U:       p.rotate(V(1, 0, 0)),
		V:       p.rotate(V(0, 1, 0)),
		UOffset: 0.17,
		VOffset: -0.05,
	}
}
func (p *Plate) Style() HatchStyle { return crossLines(0.128, 0.0068) }
func (p *Plate) Darkness(pos, n, view Vec3) float64 {
	d := litDarkness(n, view, V(-0.58, 0.30, 0.58), 0.08)
	edge := math.Abs(n.Dot(p.rotate(V(0, 0, 1))))
	return clamp(d+(1-edge)*0.28, 0, 1)
}
