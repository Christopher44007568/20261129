package scene

import (
	"errors"
	"fmt"
	"math"

	"portalrender/internal/geom"
)

type Color struct {
	R, G, B float64
}

func (c Color) Clamp() Color {
	return Color{
		R: math.Max(0, math.Min(1, c.R)),
		G: math.Max(0, math.Min(1, c.G)),
		B: math.Max(0, math.Min(1, c.B)),
	}
}

type WallAxis uint8

const (
	// AxisX means a wall at x=Plane; its opening runs along Z.
	AxisX WallAxis = iota
	// AxisZ means a wall at z=Plane; its opening runs along X.
	AxisZ
)

type Room struct {
	ID     string
	Name   string
	Bounds geom.AABB
	Color  Color
}

type Portal struct {
	ID    string
	RoomA string
	RoomB string
	Axis  WallAxis
	Plane float64
	U0    float64
	U1    float64
	Y0    float64
	Y1    float64
}

func (p Portal) Neighbor(room string) (string, bool) {
	switch room {
	case p.RoomA:
		return p.RoomB, true
	case p.RoomB:
		return p.RoomA, true
	default:
		return "", false
	}
}

func (p Portal) Center() geom.Vec3 {
	u := (p.U0 + p.U1) * 0.5
	y := (p.Y0 + p.Y1) * 0.5
	if p.Axis == AxisX {
		return geom.Vec3{X: p.Plane, Y: y, Z: u}
	}
	return geom.Vec3{X: u, Y: y, Z: p.Plane}
}

// Opening returns the portal slab expanded in every direction. A nonzero
// expansion lets object queries conservatively retain geometry touching a
// door frame without changing the rendered opening itself.
func (p Portal) Opening(expand float64) geom.AABB {
	y0, y1 := p.Y0-expand, p.Y1+expand
	u0, u1 := p.U0-expand, p.U1+expand
	if p.Axis == AxisX {
		return geom.NewAABB(
			geom.Vec3{X: p.Plane - expand, Y: y0, Z: u0},
			geom.Vec3{X: p.Plane + expand, Y: y1, Z: u1},
		)
	}
	return geom.NewAABB(
		geom.Vec3{X: u0, Y: y0, Z: p.Plane - expand},
		geom.Vec3{X: u1, Y: y1, Z: p.Plane + expand},
	)
}

type Object struct {
	ID     string
	RoomID string
	Kind   string
	Bounds geom.AABB
	Color  Color
}

type Scene struct {
	Rooms   []Room
	Portals []Portal
	Objects []Object

	roomsByID   map[string]int
	objectsByID map[string]int
	roomPortals map[string][]int
}

func New(rooms []Room, portals []Portal, objects []Object) (*Scene, error) {
	s := &Scene{
		Rooms:       append([]Room(nil), rooms...),
		Portals:     append([]Portal(nil), portals...),
		Objects:     append([]Object(nil), objects...),
		roomsByID:   make(map[string]int, len(rooms)),
		objectsByID: make(map[string]int, len(objects)),
		roomPortals: make(map[string][]int, len(rooms)),
	}
	for i, room := range s.Rooms {
		if room.ID == "" {
			return nil, errors.New("scene: room has an empty ID")
		}
		if _, exists := s.roomsByID[room.ID]; exists {
			return nil, fmt.Errorf("scene: duplicate room %q", room.ID)
		}
		if room.Bounds.Max.X <= room.Bounds.Min.X ||
			room.Bounds.Max.Y <= room.Bounds.Min.Y ||
			room.Bounds.Max.Z <= room.Bounds.Min.Z {
			return nil, fmt.Errorf("scene: room %q has invalid bounds", room.ID)
		}
		s.roomsByID[room.ID] = i
	}
	for i, object := range s.Objects {
		if _, exists := s.roomsByID[object.RoomID]; !exists {
			return nil, fmt.Errorf("scene: object %q has unknown room %q", object.ID, object.RoomID)
		}
		if _, exists := s.objectsByID[object.ID]; exists {
			return nil, fmt.Errorf("scene: duplicate object %q", object.ID)
		}
		s.objectsByID[object.ID] = i
	}
	for i, portal := range s.Portals {
		if _, ok := s.roomsByID[portal.RoomA]; !ok {
			return nil, fmt.Errorf("scene: portal %q has unknown room %q", portal.ID, portal.RoomA)
		}
		if _, ok := s.roomsByID[portal.RoomB]; !ok {
			return nil, fmt.Errorf("scene: portal %q has unknown room %q", portal.ID, portal.RoomB)
		}
		if portal.RoomA == portal.RoomB {
			return nil, fmt.Errorf("scene: portal %q joins one room to itself", portal.ID)
		}
		if portal.U1 <= portal.U0 || portal.Y1 <= portal.Y0 {
			return nil, fmt.Errorf("scene: portal %q has an invalid opening", portal.ID)
		}
		if err := s.validatePortalWall(portal); err != nil {
			return nil, err
		}
		s.roomPortals[portal.RoomA] = append(s.roomPortals[portal.RoomA], i)
		s.roomPortals[portal.RoomB] = append(s.roomPortals[portal.RoomB], i)
	}
	return s, nil
}

func (s *Scene) validatePortalWall(portal Portal) error {
	a := s.Rooms[s.roomsByID[portal.RoomA]].Bounds
	b := s.Rooms[s.roomsByID[portal.RoomB]].Bounds
	const eps = 1e-6
	hasPlane := func(bounds geom.AABB) bool {
		if portal.Axis == AxisX {
			return math.Abs(bounds.Min.X-portal.Plane) < eps || math.Abs(bounds.Max.X-portal.Plane) < eps
		}
		return math.Abs(bounds.Min.Z-portal.Plane) < eps || math.Abs(bounds.Max.Z-portal.Plane) < eps
	}
	if !hasPlane(a) || !hasPlane(b) {
		return fmt.Errorf("scene: portal %q is not on both room boundaries", portal.ID)
	}
	return nil
}

func (s *Scene) Room(id string) (Room, bool) {
	i, ok := s.roomsByID[id]
	if !ok {
		return Room{}, false
	}
	return s.Rooms[i], true
}

func (s *Scene) Portal(id string) (Portal, bool) {
	for _, portal := range s.Portals {
		if portal.ID == id {
			return portal, true
		}
	}
	return Portal{}, false
}

func (s *Scene) PortalsForRoom(roomID string) []Portal {
	indices := s.roomPortals[roomID]
	result := make([]Portal, 0, len(indices))
	for _, i := range indices {
		result = append(result, s.Portals[i])
	}
	return result
}

func (s *Scene) ObjectsForRoom(roomID string) []Object {
	result := make([]Object, 0)
	for _, object := range s.Objects {
		if object.RoomID == roomID {
			result = append(result, object)
		}
	}
	return result
}

// LocateRoom finds the room containing a camera point. At a shared boundary,
// the room whose center is nearest wins; real camera placements should remain
// inside one room rather than inside the wall volume.
func (s *Scene) LocateRoom(point geom.Vec3) (Room, bool) {
	var best Room
	bestDistance := math.Inf(1)
	found := false
	for _, room := range s.Rooms {
		if !room.Bounds.Contains(point, 1e-5) {
			continue
		}
		d := room.Bounds.Center().Sub(point).Length()
		if d < bestDistance {
			best, bestDistance, found = room, d, true
		}
	}
	return best, found
}
