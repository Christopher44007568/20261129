package vrfocus

import (
	"errors"
	"math"
)

type material int

const (
	matFloor material = iota
	matWall
	matFocus
	matNear
	matFar
	matSky
)

// Scene is defined entirely in world space. The focus sphere centre is the
// exact anchor used for both eye projections and the attention cue.
type Scene struct {
	FocusTarget Vec3
	FocusRadius float64
	NearTarget  Vec3
	NearRadius  float64
	FarTarget   Vec3
	FarRadius   float64
	FloorY      float64
	WallZ       float64
}

func DefaultScene() Scene {
	return Scene{
		FocusTarget: Vec3{X: 0.10, Y: -0.01, Z: 1.70},
		FocusRadius: 0.15,
		NearTarget:  Vec3{X: -0.54, Y: 0.08, Z: 1.02},
		NearRadius:  0.105,
		FarTarget:   Vec3{X: 0.62, Y: 0.20, Z: 3.40},
		FarRadius:   0.22,
		FloorY:      -0.82,
		WallZ:       6.0,
	}
}

func (s Scene) Validate() error {
	if !s.FocusTarget.IsFinite() || s.FocusTarget.Z <= 0.2 {
		return errors.New("focus target must be finite and at least 0.2 m in front")
	}
	if !isFinite(s.FocusRadius) || !isFinite(s.NearRadius) || !isFinite(s.FarRadius) ||
		s.FocusRadius <= 0 || s.NearRadius <= 0 || s.FarRadius <= 0 {
		return errors.New("scene object radii must be positive")
	}
	if !s.NearTarget.IsFinite() || !s.FarTarget.IsFinite() ||
		s.NearTarget.Z <= 0 || s.FarTarget.Z <= 0 {
		return errors.New("scene marker targets must be finite and in front")
	}
	if !isFinite(s.WallZ) || !isFinite(s.FloorY) || s.WallZ <= 0 || s.FloorY >= 0 {
		return errors.New("wall must be in front and floor below the viewer")
	}
	return nil
}

type hit struct {
	Distance float64
	Point    Vec3
	Normal   Vec3
	Material material
}

// Raycast traces the world-space scene from one eye's nodal point.
func (s Scene) Raycast(origin, direction Vec3) hit {
	direction = direction.Normalize()
	t := 0.002
	for i := 0; i < 144; i++ {
		p := origin.Add(direction.Scale(t))
		distance, mat := s.distance(p)
		if distance < 0.0009 {
			return hit{
				Distance: t,
				Point:    p,
				Normal:   s.normal(p),
				Material: mat,
			}
		}
		t += math.Max(distance, 0.0008)
		if t > s.WallZ+1 {
			break
		}
	}
	return hit{
		Distance: s.WallZ + 1,
		Point:    origin.Add(direction.Scale(s.WallZ + 1)),
		Normal:   Vec3{Z: -1},
		Material: matSky,
	}
}

func (s Scene) distance(p Vec3) (float64, material) {
	best := p.Y - s.FloorY
	mat := matFloor

	if d := s.WallZ - p.Z; d < best {
		best, mat = d, matWall
	}
	if d := p.Sub(s.FocusTarget).Length() - s.FocusRadius; d < best {
		best, mat = d, matFocus
	}
	if d := p.Sub(s.NearTarget).Length() - s.NearRadius; d < best {
		best, mat = d, matNear
	}
	if d := p.Sub(s.FarTarget).Length() - s.FarRadius; d < best {
		best, mat = d, matFar
	}
	return best, mat
}

func (s Scene) normal(p Vec3) Vec3 {
	const e = 0.001
	dx, _ := s.distance(Vec3{X: p.X + e, Y: p.Y, Z: p.Z})
	dx0, _ := s.distance(Vec3{X: p.X - e, Y: p.Y, Z: p.Z})
	dy, _ := s.distance(Vec3{X: p.X, Y: p.Y + e, Z: p.Z})
	dy0, _ := s.distance(Vec3{X: p.X, Y: p.Y - e, Z: p.Z})
	dz, _ := s.distance(Vec3{X: p.X, Y: p.Y, Z: p.Z + e})
	dz0, _ := s.distance(Vec3{X: p.X, Y: p.Y, Z: p.Z - e})
	return Vec3{X: dx - dx0, Y: dy - dy0, Z: dz - dz0}.Normalize()
}

type rgb struct {
	R float64
	G float64
	B float64
}

func (c rgb) Scale(s float64) rgb {
	return rgb{R: c.R * s, G: c.G * s, B: c.B * s}
}

func (s Scene) shade(h hit, ray Vec3) rgb {
	base := s.baseColor(h.Point, h.Material)
	light := Vec3{X: -0.40, Y: 0.78, Z: -0.34}.Normalize()
	diffuse := math.Max(0, h.Normal.Dot(light))
	rim := math.Pow(1-math.Max(0, -h.Normal.Dot(ray)), 3)

	ambient := 0.18
	emissive := 0.0
	switch h.Material {
	case matFocus:
		ambient, emissive = 0.32, 0.32
	case matNear:
		ambient, emissive = 0.27, 0.12
	case matFar:
		ambient, emissive = 0.25, 0.08
	}
	shade := ambient + 0.72*diffuse + 0.10*rim + emissive
	fog := math.Exp(-math.Max(0, h.Distance-4) * 0.055)
	return base.Scale(shade * fog)
}

func (s Scene) baseColor(p Vec3, mat material) rgb {
	switch mat {
	case matFocus:
		dx := math.Abs(p.X - s.FocusTarget.X)
		dy := math.Abs(p.Y - s.FocusTarget.Y)
		if math.Mod(math.Floor(dx/0.035)+math.Floor(dy/0.035), 2) < 1 {
			return rgb{R: 0.70, G: 0.96, B: 1.0}
		}
		return rgb{R: 0.12, G: 0.52, B: 0.64}
	case matNear:
		if math.Mod(math.Floor(p.Y*45)+math.Floor(p.Z*45), 2) < 1 {
			return rgb{R: 1.0, G: 0.60, B: 0.18}
		}
		return rgb{R: 0.64, G: 0.20, B: 0.05}
	case matFar:
		if math.Mod(math.Floor(p.X*28)+math.Floor(p.Y*28), 2) < 1 {
			return rgb{R: 0.22, G: 0.58, B: 0.92}
		}
		return rgb{R: 0.04, G: 0.16, B: 0.34}
	case matFloor:
		if math.Mod(math.Floor((p.X+8)*3.2)+math.Floor((p.Z+2)*3.2), 2) < 1 {
			return rgb{R: 0.24, G: 0.27, B: 0.31}
		}
		return rgb{R: 0.075, G: 0.09, B: 0.12}
	case matWall:
		if math.Mod(math.Floor((p.X+8)*2.5)+math.Floor((p.Y+3)*2.5), 2) < 1 {
			return rgb{R: 0.085, G: 0.12, B: 0.16}
		}
		return rgb{R: 0.025, G: 0.04, B: 0.065}
	default:
		return rgb{R: 0.02, G: 0.03, B: 0.055}
	}
}
