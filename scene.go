package main

import "sort"

// ShapeKind identifies the geometry used for coverage testing.
type ShapeKind uint8

const (
	// ShapeCircle treats P as center and R as radius.
	ShapeCircle ShapeKind = iota
	// ShapeRect treats P as the top-left corner and R as (width, height).
	ShapeRect
)

// Object is a single renderable instance. Its ID is assigned once and never
// changes, even when the object migrates between material batches.
type Object struct {
	ID       uint64
	Material Material
	Shape    ShapeKind
	// P is the circle center or rectangle top-left, in pixel coordinates.
	P [2]float64
	// R is the circle radius or rectangle (width, height).
	R [2]float64
	// Z is view depth: smaller values are closer to the camera.
	Z float64
}

// covers reports whether the object covers pixel center (x+0.5, y+0.5) and
// returns the interpolated depth at that fragment. Geometry is flat in depth
// so the fragment depth equals the object depth.
func (o *Object) covers(x, y int) (float64, bool) {
	px := float64(x) + 0.5
	py := float64(y) + 0.5
	switch o.Shape {
	case ShapeCircle:
		dx := px - o.P[0]
		dy := py - o.P[1]
		if dx*dx+dy*dy <= o.R[0]*o.R[0] {
			return o.Z, true
		}
	case ShapeRect:
		if px >= o.P[0] && px < o.P[0]+o.R[0] &&
			py >= o.P[1] && py < o.P[1]+o.R[1] {
			return o.Z, true
		}
	}
	return 0, false
}

// Scene is an ordered collection of objects with a monotonic ID allocator.
type Scene struct {
	objects []*Object
	nextID  uint64
}

// Add registers an object and assigns it a stable, never-reused ID.
func (s *Scene) Add(o *Object) *Object {
	s.nextID++
	o.ID = s.nextID
	s.objects = append(s.objects, o)
	return o
}

// Objects returns the scene contents in insertion order.
func (s *Scene) Objects() []*Object { return s.objects }

// Find returns the object carrying id, or nil when it is absent.
func (s *Scene) Find(id uint64) *Object {
	for _, o := range s.objects {
		if o.ID == id {
			return o
		}
	}
	return nil
}

// transparentOrder sorts a copy of objects back to front for alpha blending.
// The tie breakers (depth, then stable ID, then pointer) make the ordering
// total so both render paths produce identical output.
func transparentOrder(objects []*Object) []*Object {
	out := append([]*Object(nil), objects...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Z != b.Z {
			return a.Z > b.Z // larger depth first => far to near
		}
		return a.ID < b.ID
	})
	return out
}
