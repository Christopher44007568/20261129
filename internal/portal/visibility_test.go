package portal

import (
	"math"
	"testing"

	"portalrender/internal/demo"
	"portalrender/internal/geom"
	"portalrender/internal/scene"
)

func TestFinalQueryKeepsBackStudyCulled(t *testing.T) {
	s := mustDemo(t)
	result := mustCompute(t, s, demo.FinalCamera(16.0/9.0))

	states := roomStates(result)
	if result.CameraRoom != "living" {
		t.Fatalf("camera room = %q, want living", result.CameraRoom)
	}
	if states["living"] != Current || states["bedroom"] != Visible || states["study"] != Culled {
		t.Fatalf("unexpected room states: %#v", states)
	}
	if len(result.PortalUses) != 1 ||
		result.PortalUses[0].PortalID != "door_living_bedroom" {
		t.Fatalf("unexpected portal traversal: %#v", result.PortalUses)
	}
	for _, object := range result.VisibleObjects() {
		if object.RoomID == "study" {
			t.Fatalf("unqueried study object %q leaked into visible set", object.ID)
		}
	}
}

func TestDoorFrameObjectIsConservativelyRetained(t *testing.T) {
	s := mustDemo(t)
	result := mustCompute(t, s, demo.FinalCamera(16.0/9.0))

	hit, ok := objectHit(result, "bedroom", "door_crate")
	if !ok {
		t.Fatal("crate straddling the door reveal was omitted")
	}
	assertObjectAtBoundary(t, hit)

	object := hit.Object
	centerZ := (object.Bounds.Min.Z + object.Bounds.Max.Z) * 0.5
	if centerZ >= 2.20 {
		t.Fatalf("test crate center z=%.3f should be outside the physical opening", centerZ)
	}
	if object.Bounds.Max.Z <= 2.20 {
		t.Fatal("test crate must overlap the physical opening")
	}
}

func TestCameraAgainstWallCannotQueryOtherRooms(t *testing.T) {
	s := mustDemo(t)
	camera := demo.FinalCamera(16.0 / 9.0)
	camera.Position = geom.Vec3{X: 5.90, Y: 1.62, Z: 4.90}
	camera.Yaw = math.Pi * 0.5
	result := mustCompute(t, s, camera)

	states := roomStates(result)
	if states["living"] != Current {
		t.Fatalf("camera room state = %s, want current", states["living"])
	}
	if states["bedroom"] != Culled || states["study"] != Culled {
		t.Fatalf("wall-adjacent camera queried through the wall: %#v", states)
	}
	if len(result.PortalUses) != 0 {
		t.Fatalf("portal traversal crossed a wall: %#v", result.PortalUses)
	}
}

func TestFrustumPropagatesAcrossTwoPortals(t *testing.T) {
	s := mustThreeRooms(t)
	camera := geom.Camera{
		Position: geom.Vec3{X: 1, Y: 1.6, Z: 2},
		Yaw:      math.Pi / 2,
		FOVY:     math.Pi / 3,
		Aspect:   16.0 / 9.0,
		Near:     0.03,
		Far:      50,
	}
	result := mustCompute(t, s, camera)

	states := roomStates(result)
	if states["r1"] != Current || states["r2"] != Visible || states["r3"] != Visible {
		t.Fatalf("two-level portal traversal failed: %#v", states)
	}
	room3 := roomResult(result, "r3")
	if len(room3.PortalChain) != 2 ||
		room3.PortalChain[0] != "p1" || room3.PortalChain[1] != "p2" {
		t.Fatalf("r3 portal chain = %#v, want [p1 p2]", room3.PortalChain)
	}
	if _, ok := objectHit(result, "r3", "far_marker"); !ok {
		t.Fatal("object behind the second portal was not queried")
	}
}

func TestSecondPortalCannotWidenFirstPropagation(t *testing.T) {
	rooms := []scene.Room{
		{ID: "r1", Name: "one", Bounds: wideRoom(0, 4)},
		{ID: "r2", Name: "two", Bounds: wideRoom(4, 8)},
		{ID: "r3", Name: "three", Bounds: wideRoom(8, 12)},
	}
	portals := []scene.Portal{
		{ID: "narrow", RoomA: "r1", RoomB: "r2", Axis: scene.AxisX, Plane: 4, U0: 1.0, U1: 1.2, Y0: 0, Y1: 2.2},
		{ID: "wide", RoomA: "r2", RoomB: "r3", Axis: scene.AxisX, Plane: 8, U0: 0.0, U1: 3.5, Y0: 0, Y1: 2.2},
	}
	objects := []scene.Object{{
		ID: "low_marker", RoomID: "r3",
		Bounds: geom.NewAABB(geom.Vec3{X: 9, Y: 0, Z: 0.72}, geom.Vec3{X: 9.3, Y: 0.8, Z: 0.76}),
	}}
	s, err := scene.New(rooms, portals, objects)
	if err != nil {
		t.Fatal(err)
	}
	camera := geom.Camera{
		Position: geom.Vec3{X: 1, Y: 1.6, Z: 1.0},
		Yaw:      math.Pi / 2,
		FOVY:     math.Pi / 3,
		Aspect:   16.0 / 9.0,
		Near:     0.03,
		Far:      50,
	}
	result := mustCompute(t, s, camera)
	if roomStates(result)["r3"] != Visible {
		t.Fatal("test setup should leave a valid narrow sliver of r3")
	}
	if hit, ok := objectHit(result, "r3", "low_marker"); ok {
		t.Fatalf("second portal widened the first portal's propagated frustum: region=%s", hit.Region)
	}
}

func mustDemo(t *testing.T) *scene.Scene {
	t.Helper()
	s, err := demo.Build()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustThreeRooms(t *testing.T) *scene.Scene {
	t.Helper()
	rooms := []scene.Room{
		{ID: "r1", Name: "one", Bounds: box(0, 0, 4, 4, 2.8)},
		{ID: "r2", Name: "two", Bounds: box(4, 0, 8, 4, 2.8)},
		{ID: "r3", Name: "three", Bounds: box(8, 0, 12, 4, 2.8)},
	}
	portals := []scene.Portal{
		{ID: "p1", RoomA: "r1", RoomB: "r2", Axis: scene.AxisX, Plane: 4, U0: 1.2, U1: 2.8, Y0: 0, Y1: 2.2},
		{ID: "p2", RoomA: "r2", RoomB: "r3", Axis: scene.AxisX, Plane: 8, U0: 1.2, U1: 2.8, Y0: 0, Y1: 2.2},
	}
	objects := []scene.Object{
		{ID: "middle_marker", RoomID: "r2", Bounds: box(5.8, 0, 6.4, 2.5, 0.6)},
		{ID: "far_marker", RoomID: "r3", Bounds: box(9.2, 0, 9.8, 2.2, 0.6)},
	}
	s, err := scene.New(rooms, portals, objects)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func wideRoom(minX, maxX float64) geom.AABB {
	return geom.NewAABB(
		geom.Vec3{X: minX, Y: 0, Z: 0},
		geom.Vec3{X: maxX, Y: 2.8, Z: 4},
	)
}

func box(minX, minY, maxX, maxZ, maxY float64) geom.AABB {
	return geom.NewAABB(
		geom.Vec3{X: minX, Y: minY, Z: minY},
		geom.Vec3{X: maxX, Y: maxY, Z: maxZ},
	)
}

func mustCompute(t *testing.T, s *scene.Scene, camera geom.Camera) Result {
	t.Helper()
	result, err := Compute(s, camera, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func roomStates(result Result) map[string]RoomState {
	states := make(map[string]RoomState, len(result.Rooms))
	for _, room := range result.Rooms {
		states[room.RoomID] = room.State
	}
	return states
}

func roomResult(result Result, roomID string) RoomVisibility {
	for _, room := range result.Rooms {
		if room.RoomID == roomID {
			return room
		}
	}
	return RoomVisibility{}
}

func objectHit(result Result, roomID, objectID string) (ObjectHit, bool) {
	for _, room := range result.Rooms {
		if room.RoomID != roomID {
			continue
		}
		for _, hit := range room.Objects {
			if hit.Object.ID == objectID {
				return hit, true
			}
		}
	}
	return ObjectHit{}, false
}

func assertObjectAtBoundary(t *testing.T, hit ObjectHit) {
	t.Helper()
	if hit.Region != geom.Boundary {
		t.Fatalf("%s region = %s, want boundary", hit.Object.ID, hit.Region)
	}
}
