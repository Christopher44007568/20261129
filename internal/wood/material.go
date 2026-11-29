package wood

import "math"

var (
	keyLight  = V(0.52, 0.72, 0.62).Normalize()
	fillLight = V(-0.62, 0.18, -0.42).Normalize()
)

func woodColor(s Sample) Vec3 {
	early := V(0.870, 0.695, 0.455)
	late := V(0.455, 0.275, 0.145)
	t := smoothstep(0.20, 0.78, s.Density)
	c := early.Lerp(late, t)

	ageTone := 0.018 * math.Sin(float64(s.Ring)*1.37+0.4)
	fiberTone := (s.Fiber - 0.5) * 0.045
	c.X += ageTone + fiberTone*0.8
	c.Y += ageTone*0.62 + fiberTone*0.5
	c.Z += ageTone*0.25 + fiberTone*0.25

	// Very narrow ray flecks keep latewood from looking like a flat gradient.
	fleck := smoothstep(0.72, 0.88, s.Fiber)
	c = c.Sub(V(0.055, 0.043, 0.030).Mul(fleck))
	return c
}

// shadePoint shades a sample on a cut plane. The normal perturbation comes from
// the in-plane gradient of the same density field, so grain relief is projected
// naturally on every section rather than being an overlaid XY texture.
func shadePoint(f *Field, spec *Specimen, hit Hit, view Vec3) Vec3 {
	s := f.SampleAt(hit.Point)
	base := woodColor(s)
	n := hit.Plane.Normal

	grad := f.Gradient(hit.Point)
	gradTangent := grad.Sub(n.Mul(grad.Dot(n)))
	bumped := n.Sub(gradTangent.Mul(0.0017)).Normalize()

	d1 := math.Max(bumped.Dot(keyLight), 0)
	d2 := math.Max(bumped.Dot(fillLight), 0)
	lambert := 0.50 + 0.45*d1 + 0.14*d2

	half := keyLight.Add(view).Normalize()
	specular := math.Pow(math.Max(bumped.Dot(half), 0), 34) * 0.075

	slack := spec.EdgeSlack(hit)
	edgeAO := 0.72 + 0.28*smoothstep(0.0, 0.030, slack)
	const edgeWidth = 0.010
	bevel := 1 + 0.16*(1-smoothstep(0.0, edgeWidth, slack))

	shade := lambert * edgeAO * bevel
	c := base.Mul(shade).Add(V(1.0, 0.88, 0.68).Mul(specular))

	if hit.Face == FaceTransverse {
		c = c.Mul(1.025)
	} else if hit.Face == FaceOblique {
		c = c.Mul(0.985)
	}
	return c
}

func backgroundColor(nx, ny, aspect float64) Vec3 {
	dx := (nx - aspect*0.5) / (aspect * 0.78)
	dy := (ny - 0.5) / 0.86
	radial := math.Sqrt(dx*dx + dy*dy)
	base := V(0.916, 0.891, 0.842)
	warm := V(0.930, 0.885, 0.812)
	c := base.Lerp(warm, 0.32*math.Max(1-radial, 0))
	c = c.Mul(1 - 0.095*math.Min(radial*radial, 1))
	return c
}

func toneMap(c Vec3) (uint8, uint8, uint8) {
	const exposure = 1.10
	x, y, z := c.X*exposure, c.Y*exposure, c.Z*exposure
	return uint8(clamp(x, 0, 1)*255 + 0.5),
		uint8(clamp(y, 0, 1)*255 + 0.5),
		uint8(clamp(z, 0, 1)*255 + 0.5)
}
