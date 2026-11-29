package wood

import "math"

// Sample describes one point in the continuous wood volume.
type Sample struct {
	Density  float64 // 0 = earlywood, 1 = dense latewood
	Phase    float64 // dimensionless position within an annual ring
	Ring     int
	Radial   float64
	Angle    float64
	Fiber    float64
	Latewood float64
}

// Field is a deterministic, continuous description of a tree stem. Annual
// rings are level sets of Radial, so every cutting plane samples the same
// volume instead of receiving a separately painted 2D texture.
type Field struct {
	Seed      uint64
	RingWidth float64
	RadiusX   float64
	RadiusY   float64
	PithX     float64
	PithY     float64
}

func NewField(seed uint64) *Field {
	return &Field{
		Seed:      seed,
		RingWidth: 0.0292,
		RadiusX:   1.025,
		RadiusY:   0.865,
		PithX:     -0.055,
		PithY:     0.013,
	}
}

// PithCenter returns the wandering center of the stem at axial position z.
func (f *Field) PithCenter(z float64) (float64, float64) {
	zn := z / 0.24
	cx := f.PithX + 0.036*math.Sin(2.05*zn+0.62) + 0.008*math.Sin(5.1*zn-0.4)
	cy := f.PithY + 0.014*math.Sin(1.45*zn-0.25) + 0.0045*math.Sin(5.7*zn+1.1)
	return cx, cy
}

// Radial maps a world point onto the normalized radial coordinate of the stem.
// The angular and axial perturbations make annual rings non-circular in 3D.
func (f *Field) Radial(p Vec3) (r, angle float64) {
	cx, cy := f.PithCenter(p.Z)
	u := (p.X - cx) / f.RadiusX
	v := (p.Y - cy) / f.RadiusY
	angle = math.Atan2(v, u)
	r = math.Hypot(u, v)
	zn := p.Z / 0.24

	wobble := 0.0062*math.Sin(3*angle+0.55) +
		0.0031*math.Sin(7*angle+1.35) +
		0.0015*math.Sin(13*angle-0.72) +
		0.0024*math.Sin(2*angle+1.75*zn+0.3) +
		0.0012*math.Sin(5*angle-1.3*zn+0.9)
	r += wobble * smoothstep(0.025, 0.11, r)
	return r, angle
}

func (f *Field) SampleAt(p Vec3) Sample {
	r, angle := f.Radial(p)
	ringPhase := r/f.RingWidth +
		0.068*math.Sin(17.0*r+0.55) +
		0.026*math.Sin(46.0*r-1.1)
	if ringPhase < 0 {
		ringPhase = 0
	}
	ring := int(math.Floor(ringPhase))
	frac := ringPhase - float64(ring)

	// Latewood forms a progressively denser band near the end of a growth
	// season. The next ring resets to porous earlywood at the boundary.
	late := smoothstep(0.43, 0.84, frac)
	late += 0.16 * smoothstep(0.91, 0.985, frac)
	late = clamp(late, 0, 1)
	strength := 0.73 + 0.13*math.Sin(float64(ring)*1.61+0.72) +
		0.045*math.Sin(float64(ring)*0.41-1.3)

	fiber := fbm(p.X*76+p.Z*0.22, p.Y*76-p.Z*0.11, p.Z*7.2, f.Seed, 3)
	pores := fbm(p.X*205-0.17*p.Z, p.Y*205+0.09*p.Z, p.Z*31, f.Seed^0xa511e9b3, 2)
	pore := smoothstep(0.63, 0.80, pores)

	density := 0.22 + 0.55*late*strength + (fiber-0.5)*0.085 - pore*0.045
	pith := smoothstep(0.003, 0.030, r)
	density = 0.18 + (density-0.18)*pith
	density = clamp(density, 0.06, 1)

	return Sample{
		Density:  density,
		Phase:    frac,
		Ring:     ring,
		Radial:   r,
		Angle:    angle,
		Fiber:    fiber,
		Latewood: late,
	}
}

func (f *Field) Density(p Vec3) float64 { return f.SampleAt(p).Density }

func (f *Field) Gradient(p Vec3) Vec3 {
	const h = 0.00125
	return V(
		(f.Density(V(p.X+h, p.Y, p.Z))-f.Density(V(p.X-h, p.Y, p.Z)))/(2*h),
		(f.Density(V(p.X, p.Y+h, p.Z))-f.Density(V(p.X, p.Y-h, p.Z)))/(2*h),
		(f.Density(V(p.X, p.Y, p.Z+h))-f.Density(V(p.X, p.Y, p.Z-h)))/(2*h),
	)
}
