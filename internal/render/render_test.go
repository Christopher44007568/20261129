package render

import (
	"math"
	"testing"

	"portalrender/internal/demo"
	"portalrender/internal/geom"
	"portalrender/internal/portal"
	"portalrender/internal/scene"
)

func TestRendererNeverDrawsCulledRoomObject(t *testing.T) {
	rooms := []scene.Room{
		{ID: "front", Name: "front", Bounds: testBox(0, 0, 4, 3, 2.8), Color: scene.Color{R: 0.22, G: 0.26, B: 0.28}},
		{ID: "back", Name: "back", Bounds: testBox(4, 0, 8, 3, 2.8), Color: scene.Color{R: 0.20, G: 0.23, B: 0.25}},
	}
	portals := []scene.Portal{{
		ID: "door", RoomA: "front", RoomB: "back",
		Axis: scene.AxisX, Plane: 4, U0: 1.0, U1: 2.0, Y0: 0, Y1: 2.2,
	}}
	objects := []scene.Object{{
		ID: "red_back", RoomID: "back", Bounds: testBox(4.2, 0, 7, 2.9, 2.4),
		Color: scene.Color{R: 1, G: 0, B: 0},
	}}
	s, err := scene.New(rooms, portals, objects)
	if err != nil {
		t.Fatal(err)
	}
	camera := geom.Camera{
		Position: geom.Vec3{X: 3.85, Y: 1.55, Z: 2.75},
		Yaw:      math.Pi * 0.5,
		FOVY:     math.Pi / 3,
		Aspect:   16.0 / 9.0,
		Near:     0.03,
		Far:      50,
	}
	result, err := portal.Compute(s, camera, portal.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, room := range result.Rooms {
		if room.RoomID == "back" && room.State != portal.Culled {
			t.Fatalf("back room was queried through a wall: %s", room.State)
		}
	}

	img := RenderScene(s, camera, result, 320, 180)
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if c.R > 100 && c.G < 35 && c.B < 35 {
				t.Fatalf("culled red object reached pixel (%d,%d): %#v", x, y, c)
			}
		}
	}
}

func TestDoorRevealObjectProducesVisiblePixels(t *testing.T) {
	s, err := demo.Build()
	if err != nil {
		t.Fatal(err)
	}
	camera := demo.FinalCamera(16.0 / 9.0)
	result, err := portal.Compute(s, camera, portal.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	img := RenderScene(s, camera, result, 480, 270)
	orangePixels := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if c.R > 185 && c.G > 85 && c.G < 190 && c.B < 75 {
				orangePixels++
			}
		}
	}
	if orangePixels < 20 {
		t.Fatalf("door-reveal crate has only %d visible pixels", orangePixels)
	}
}

func testBox(minX, minZ, maxX, maxZ, maxY float64) geom.AABB {
	return geom.NewAABB(
		geom.Vec3{X: minX, Y: 0, Z: minZ},
		geom.Vec3{X: maxX, Y: maxY, Z: maxZ},
	)
}
