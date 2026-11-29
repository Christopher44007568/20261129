package main

import "math"

// Probe is a local reflection probe with a captured cubemap and a
// spherical influence volume with soft boundary falloff.
type Probe struct {
	Name   string
	Pos    Vec3
	Radius float64
	Blend  float64 // boundary blend band width
	Res    int
	Faces  [6][]Vec3 // face-major cubemap, Res x Res per face
}

// NewProbe creates a probe; cubemap is captured lazily via Capture.
func NewProbe(name string, pos Vec3, radius float64, res int) *Probe {
	return &Probe{Name: name, Pos: pos, Radius: radius, Blend: 2.0, Res: res}
}

// cubeFaceDir maps (face, u, v) in [-1,1] to a world direction.
func cubeFaceDir(face int, u, v float64) Vec3 {
	switch face {
	case 0:
		return V(1, -v, -u) // +X
	case 1:
		return V(-1, -v, u) // -X
	case 2:
		return V(u, 1, v) // +Y
	case 3:
		return V(u, -1, -v) // -Y
	case 4:
		return V(u, -v, 1) // +Z
	default:
		return V(-u, -v, -1) // -Z
	}
}

// cubeFaceSelect picks the dominant axis face and (u, v) for direction d.
func cubeFaceSelect(d Vec3) (face int, u, v float64) {
	ax, ay, az := math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)
	switch {
	case ax >= ay && ax >= az:
		if d.X > 0 {
			return 0, -d.Z / ax, -d.Y / ax
		}
		return 1, d.Z / ax, -d.Y / ax
	case ay >= ax && ay >= az:
		if d.Y > 0 {
			return 2, d.X / ay, d.Z / ay
		}
		return 3, d.X / ay, -d.Z / ay
	default:
		if d.Z > 0 {
			return 4, d.X / az, -d.Y / az
		}
		return 5, -d.X / az, -d.Y / az
	}
}

// Capture renders the scene into the probe cubemap. Reflections inside
// the capture resolve against the environment map only (no recursion).
func (p *Probe) Capture(sc *Scene) {
	for f := 0; f < 6; f++ {
		face := make([]Vec3, p.Res*p.Res)
		for y := 0; y < p.Res; y++ {
			for x := 0; x < p.Res; x++ {
				u := 2*(float64(x)+0.5)/float64(p.Res) - 1
				v := 2*(float64(y)+0.5)/float64(p.Res) - 1
				dir := cubeFaceDir(f, u, v).Norm()
				face[y*p.Res+x] = shadeRay(sc, Ray{p.Pos, dir}, 0)
			}
		}
		p.Faces[f] = face
	}
}

// sampleDir fetches the cubemap texel nearest to direction d.
func (p *Probe) sampleDir(d Vec3) Vec3 {
	face, u, v := cubeFaceSelect(d)
	x := int(clamp((u+1)*0.5, 0, 0.9999) * float64(p.Res))
	y := int(clamp((v+1)*0.5, 0, 0.9999) * float64(p.Res))
	return p.Faces[face][y*p.Res+x]
}

// boundaryWeight returns the soft influence weight of the probe at point
// p: 1 well inside the volume, smoothly fading to 0 at the radius.
func (p *Probe) boundaryWeight(pt Vec3) float64 {
	d := pt.Sub(p.Pos).Len()
	return smoothstep(p.Radius, p.Radius-p.Blend, d)
}

// parallaxDir intersects the reflection ray with the probe's spherical
// volume and returns the direction from the probe to that intersection,
// which corrects the cubemap lookup for the probe's off-surface origin.
func (p *Probe) parallaxDir(pt, rdir Vec3) (Vec3, bool) {
	oc := pt.Sub(p.Pos)
	b := oc.Dot(rdir)
	c := oc.Dot(oc) - p.Radius*p.Radius
	disc := b*b - c
	if disc < 0 {
		return Vec3{}, false
	}
	t := -b + math.Sqrt(disc)
	if t < eps {
		return Vec3{}, false
	}
	hit := pt.Add(rdir.Scale(t))
	return hit.Sub(p.Pos).Norm(), true
}
