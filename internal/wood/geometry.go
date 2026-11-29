package wood

import "math"

// Face identifies the supports of the convex specimen. Every face exposes a
// different projection of the same volumetric ring field.
type Face int

const (
	FaceLeft Face = iota
	FaceRight
	FaceBottom
	FaceTop
	FaceBack
	FaceTransverse // +z end grain
	FaceOblique    // tilted saw cut
)

func (f Face) String() string {
	switch f {
	case FaceTransverse:
		return "transverse"
	case FaceRight:
		return "tangential"
	case FaceOblique:
		return "oblique"
	case FaceLeft:
		return "left"
	case FaceTop:
		return "top"
	case FaceBottom:
		return "bottom"
	default:
		return "back"
	}
}

// Plane is the half-space Normal dot p <= Offset.
type Plane struct {
	Normal Vec3
	Offset float64
	Face   Face
}

func (p Plane) Signed(q Vec3) float64 { return p.Normal.Dot(q) - p.Offset }

type Specimen struct {
	Planes   []Plane
	ObliqueN Vec3
}

func NewBoxSpecimen() *Specimen {
	return &Specimen{
		Planes: []Plane{
			{Normal: V(-1, 0, 0), Offset: 0.52, Face: FaceLeft},
			{Normal: V(1, 0, 0), Offset: 0.52, Face: FaceRight},
			{Normal: V(0, -1, 0), Offset: 0.38, Face: FaceBottom},
			{Normal: V(0, 1, 0), Offset: 0.38, Face: FaceTop},
			{Normal: V(0, 0, -1), Offset: 0.24, Face: FaceBack},
			{Normal: V(0, 0, 1), Offset: 0.24, Face: FaceTransverse},
		},
	}
}

// NewObliqueSpecimen cuts the same board with a broad diagonal half-space. Its
// face is large enough to be the dominant subject of the oblique projection
// rather than a narrow bevel on the corner of the end face.
func NewObliqueSpecimen() *Specimen {
	n := V(0.680, 0.160, 0.720).Normalize()
	s := NewBoxSpecimen()
	s.Planes = append(s.Planes, Plane{Normal: n, Offset: 0.20, Face: FaceOblique})
	s.ObliqueN = n
	return s
}

func SpecimenForView(name string) *Specimen {
	if name == "oblique" {
		return NewObliqueSpecimen()
	}
	return NewBoxSpecimen()
}

func (s *Specimen) PlaneFor(face Face) Plane {
	for _, p := range s.Planes {
		if p.Face == face {
			return p
		}
	}
	return Plane{}
}

type Hit struct {
	Point Vec3
	Face  Face
	Plane Plane
	T     float64
}

// Intersect finds the first visible face of the convex specimen along a ray.
// It solves all half-space entry planes and keeps the maximum entry parameter.
func (s *Specimen) Intersect(origin, direction Vec3) (Hit, bool) {
	tEnter, tExit := math.Inf(-1), math.Inf(1)
	enterPlane := -1

	for i, plane := range s.Planes {
		den := plane.Normal.Dot(direction)
		if math.Abs(den) < 1e-10 {
			if plane.Signed(origin) > 1e-9 {
				return Hit{}, false
			}
			continue
		}
		t := (plane.Offset - plane.Normal.Dot(origin)) / den
		if den < 0 {
			if t > tEnter {
				tEnter, enterPlane = t, i
			}
		} else if t < tExit {
			tExit = t
		}
	}
	if enterPlane < 0 || tEnter < 0 || tEnter >= tExit {
		return Hit{}, false
	}
	plane := s.Planes[enterPlane]
	return Hit{
		Point: origin.Add(direction.Mul(tEnter)),
		Face:  plane.Face,
		Plane: plane,
		T:     tEnter,
	}, true
}

// EdgeSlack estimates how far a face point lies from the nearest specimen edge.
// It is used only for subtle edge occlusion and a sawn-edge highlight.
func (s *Specimen) EdgeSlack(hit Hit) float64 {
	best := math.Inf(1)
	for _, p := range s.Planes {
		if p.Face == hit.Face {
			continue
		}
		slack := p.Offset - p.Normal.Dot(hit.Point)
		if slack < 0 {
			slack = 0
		}
		d := slack
		if c := math.Abs(p.Normal.Dot(hit.Plane.Normal)); c < 0.999 {
			d = slack / math.Sqrt(1-c*c)
		}
		if d < best {
			best = d
		}
	}
	return best
}
