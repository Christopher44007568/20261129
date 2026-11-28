package portal

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"portalrender/internal/geom"
	"portalrender/internal/scene"
)

type RoomState string

const (
	Current RoomState = "current"
	Visible RoomState = "visible"
	Culled  RoomState = "culled"
)

type Options struct {
	ObjectPadding float64
	PortalMargin  float64
	MaxDepth      int
	MaxJobs       int
}

func DefaultOptions() Options {
	return Options{
		ObjectPadding: 0.075,
		PortalMargin:  0.035,
		MaxDepth:      16,
		MaxJobs:       256,
	}
}

type ObjectHit struct {
	Object scene.Object
	Region geom.Region
}

type RoomVisibility struct {
	RoomID      string
	RoomName    string
	State       RoomState
	Objects     []ObjectHit
	PortalChain []string
	PathRooms   []string
	Frusta      []geom.Frustum `json:"-"`
}

type PortalUse struct {
	PortalID string
	FromRoom string
	ToRoom   string
	Path     []string
}

type Result struct {
	CameraRoom string
	Rooms      []RoomVisibility
	PortalUses []PortalUse
}

func (r Result) VisibleRoomIDs() map[string]bool {
	result := make(map[string]bool)
	for _, room := range r.Rooms {
		if room.State == Current || room.State == Visible {
			result[room.RoomID] = true
		}
	}
	return result
}

func (r Result) VisibleObjects() []scene.Object {
	seen := make(map[string]bool)
	objects := make([]scene.Object, 0)
	for _, room := range r.Rooms {
		if room.State == Culled {
			continue
		}
		for _, hit := range room.Objects {
			if seen[hit.Object.ID] {
				continue
			}
			seen[hit.Object.ID] = true
			objects = append(objects, hit.Object)
		}
	}
	sort.Slice(objects, func(i, j int) bool { return objects[i].ID < objects[j].ID })
	return objects
}

type job struct {
	roomID string
	path   []string
	chain  []string
	frust  geom.Frustum
}

func Compute(s *scene.Scene, camera geom.Camera, options Options) (Result, error) {
	if s == nil {
		return Result{}, errors.New("portal: nil scene")
	}
	if options.MaxDepth <= 0 {
		options.MaxDepth = DefaultOptions().MaxDepth
	}
	if options.MaxJobs <= 0 {
		options.MaxJobs = DefaultOptions().MaxJobs
	}
	startRoom, ok := s.LocateRoom(camera.Position)
	if !ok {
		return Result{}, fmt.Errorf("portal: camera at %v is outside every room", camera.Position)
	}

	result := Result{CameraRoom: startRoom.ID}
	byRoom := make(map[string]*RoomVisibility, len(s.Rooms))
	for _, room := range s.Rooms {
		state := Culled
		if room.ID == startRoom.ID {
			state = Current
		}
		byRoom[room.ID] = &RoomVisibility{
			RoomID:   room.ID,
			RoomName: room.Name,
			State:    state,
		}
	}

	queue := []job{{
		roomID: startRoom.ID,
		path:   []string{startRoom.ID},
		frust:  camera.Frustum(),
	}}
	visitedJobs := 0
	portalKeys := make(map[string]bool)

	for len(queue) > 0 && visitedJobs < options.MaxJobs {
		next := queue[0]
		queue = queue[1:]
		visitedJobs++

		room, exists := s.Room(next.roomID)
		if !exists {
			continue
		}
		roomResult := byRoom[room.ID]
		if len(roomResult.PathRooms) == 0 {
			roomResult.PathRooms = cloneStrings(next.path)
			roomResult.PortalChain = cloneStrings(next.chain)
		}
		roomResult.Frusta = append(roomResult.Frusta, next.frust)
		queryObjects(s, room, next.frust, options, roomResult)
		if len(next.path) >= options.MaxDepth {
			continue
		}

		for _, door := range s.PortalsForRoom(room.ID) {
			neighbor, onEitherSide := door.Neighbor(room.ID)
			if !onEitherSide || contains(next.path, neighbor) {
				continue
			}
			if !next.frust.IntersectsAABB(door.Opening(options.PortalMargin)) {
				continue
			}
			clipped, ok := clipToPortal(s, camera, next.frust, door, room.ID, options.PortalMargin)
			if !ok {
				continue
			}
			neighborRoom, ok := s.Room(neighbor)
			if !ok || clipped.ClassifyAABB(neighborRoom.Bounds) == geom.Outside {
				continue
			}
			state := byRoom[neighbor]
			if state.State == Culled {
				state.State = Visible
			}
			newPath := append(cloneStrings(next.path), neighbor)
			newChain := append(cloneStrings(next.chain), door.ID)
			queue = append(queue, job{
				roomID: neighbor,
				path:   newPath,
				chain:  newChain,
				frust:  clipped,
			})
			key := door.ID + "|" + room.ID + "|" + neighbor
			if !portalKeys[key] {
				portalKeys[key] = true
				result.PortalUses = append(result.PortalUses, PortalUse{
					PortalID: door.ID,
					FromRoom: room.ID,
					ToRoom:   neighbor,
					Path:     append([]string(nil), newPath...),
				})
			}
		}
	}

	for _, room := range s.Rooms {
		state := byRoom[room.ID]
		sort.Slice(state.Objects, func(i, j int) bool {
			return state.Objects[i].Object.ID < state.Objects[j].Object.ID
		})
		result.Rooms = append(result.Rooms, *state)
	}
	sort.Slice(result.PortalUses, func(i, j int) bool {
		return result.PortalUses[i].PortalID < result.PortalUses[j].PortalID
	})
	return result, nil
}

func queryObjects(s *scene.Scene, room scene.Room, frustum geom.Frustum, options Options, result *RoomVisibility) {
	existing := make(map[string]int, len(result.Objects))
	for i, hit := range result.Objects {
		existing[hit.Object.ID] = i
	}
	for _, object := range s.ObjectsForRoom(room.ID) {
		region := frustum.ClassifyAABB(object.Bounds.Expand(options.ObjectPadding))
		if region == geom.Outside {
			continue
		}
		if i, seen := existing[object.ID]; seen {
			if region > result.Objects[i].Region {
				result.Objects[i].Region = region
			}
			continue
		}
		existing[object.ID] = len(result.Objects)
		result.Objects = append(result.Objects, ObjectHit{Object: object, Region: region})
	}
}

func clipToPortal(s *scene.Scene, camera geom.Camera, currentFrustum geom.Frustum, door scene.Portal, currentRoom string, margin float64) (geom.Frustum, bool) {
	neighbor, ok := door.Neighbor(currentRoom)
	if !ok {
		return geom.Frustum{}, false
	}
	current, currentOK := s.Room(currentRoom)
	next, nextOK := s.Room(neighbor)
	if !currentOK || !nextOK {
		return geom.Frustum{}, false
	}

	var normal geom.Vec3
	switch door.Axis {
	case scene.AxisX:
		delta := next.Bounds.Center().X - current.Bounds.Center().X
		if math.Abs(delta) < 1e-9 {
			return geom.Frustum{}, false
		}
		normal = geom.Vec3{X: math.Copysign(1, delta)}
	case scene.AxisZ:
		delta := next.Bounds.Center().Z - current.Bounds.Center().Z
		if math.Abs(delta) < 1e-9 {
			return geom.Frustum{}, false
		}
		normal = geom.Vec3{Z: math.Copysign(1, delta)}
	default:
		return geom.Frustum{}, false
	}
	plane := geom.PlaneThrough(door.Center(), normal, "portal:"+door.ID)
	planes := []geom.Plane{plane}
	inside := door.Center()
	eye := camera.Position

	addSide := func(a, b, fallback geom.Vec3) {
		n := geom.Cross(b.Sub(a), a.Sub(eye))
		if n.Length() < 1e-9 {
			n = fallback
		}
		if geom.Dot(n, inside.Sub(eye)) < 0 {
			n = n.Mul(-1)
		}
		if n.Length() >= 1e-9 {
			planes = append(planes, geom.PlaneThrough(eye, n, "portal-side:"+door.ID))
		}
	}

	u0, u1 := door.U0-margin, door.U1+margin
	y0, y1 := door.Y0-margin, door.Y1+margin
	if door.Axis == scene.AxisX {
		addSide(geom.Vec3{X: door.Plane, Y: y0, Z: u0}, geom.Vec3{X: door.Plane, Y: y1, Z: u0}, geom.Vec3{Z: 1})
		addSide(geom.Vec3{X: door.Plane, Y: y1, Z: u1}, geom.Vec3{X: door.Plane, Y: y0, Z: u1}, geom.Vec3{Z: -1})
		addSide(geom.Vec3{X: door.Plane, Y: y0, Z: u1}, geom.Vec3{X: door.Plane, Y: y0, Z: u0}, geom.Vec3{Y: 1})
		addSide(geom.Vec3{X: door.Plane, Y: y1, Z: u0}, geom.Vec3{X: door.Plane, Y: y1, Z: u1}, geom.Vec3{Y: -1})
	} else {
		addSide(geom.Vec3{X: u0, Y: y0, Z: door.Plane}, geom.Vec3{X: u0, Y: y1, Z: door.Plane}, geom.Vec3{X: 1})
		addSide(geom.Vec3{X: u1, Y: y1, Z: door.Plane}, geom.Vec3{X: u1, Y: y0, Z: door.Plane}, geom.Vec3{X: -1})
		addSide(geom.Vec3{X: u1, Y: y0, Z: door.Plane}, geom.Vec3{X: u0, Y: y0, Z: door.Plane}, geom.Vec3{Y: 1})
		addSide(geom.Vec3{X: u0, Y: y1, Z: door.Plane}, geom.Vec3{X: u1, Y: y1, Z: door.Plane}, geom.Vec3{Y: -1})
	}
	return currentFrustum.WithPlanes(planes...), true
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func cloneStrings(values []string) []string {
	return append([]string(nil), values...)
}
