package demo

import (
	"math"

	"portalrender/internal/geom"
	"portalrender/internal/scene"
)

const roomHeight = 2.8

func Build() (*scene.Scene, error) {
	rooms := []scene.Room{
		{
			ID:   "living",
			Name: "Living room",
			Bounds: geom.NewAABB(
				geom.Vec3{X: 0, Y: 0, Z: 0},
				geom.Vec3{X: 6, Y: roomHeight, Z: 6},
			),
			Color: scene.Color{R: 0.36, G: 0.27, B: 0.20},
		},
		{
			ID:   "bedroom",
			Name: "Bedroom",
			Bounds: geom.NewAABB(
				geom.Vec3{X: 6, Y: 0, Z: 0},
				geom.Vec3{X: 12, Y: roomHeight, Z: 6},
			),
			Color: scene.Color{R: 0.22, G: 0.30, B: 0.38},
		},
		{
			ID:   "study",
			Name: "Back study",
			Bounds: geom.NewAABB(
				geom.Vec3{X: 6, Y: 0, Z: 6},
				geom.Vec3{X: 12, Y: roomHeight, Z: 11},
			),
			Color: scene.Color{R: 0.20, G: 0.34, B: 0.25},
		},
	}

	portals := []scene.Portal{
		{
			ID: "door_living_bedroom", RoomA: "living", RoomB: "bedroom",
			Axis: scene.AxisX, Plane: 6, U0: 2.20, U1: 3.60, Y0: 0, Y1: 2.16,
		},
		{
			ID: "door_bedroom_study", RoomA: "bedroom", RoomB: "study",
			Axis: scene.AxisZ, Plane: 6, U0: 6.15, U1: 6.85, Y0: 0, Y1: 2.16,
		},
	}

	objects := []scene.Object{
		box("oak_sideboard", "living", "sideboard",
			geom.Vec3{X: 0.55, Y: 0, Z: 0.45}, geom.Vec3{X: 1.85, Y: 0.92, Z: 1.05},
			scene.Color{R: 0.48, G: 0.29, B: 0.14}),
		box("teal_chair", "living", "chair",
			geom.Vec3{X: 2.45, Y: 0, Z: 1.05}, geom.Vec3{X: 3.35, Y: 0.55, Z: 1.90},
			scene.Color{R: 0.10, G: 0.48, B: 0.50}),
		box("chair_back", "living", "chair-back",
			geom.Vec3{X: 2.45, Y: 0.55, Z: 1.05}, geom.Vec3{X: 3.35, Y: 1.18, Z: 1.28},
			scene.Color{R: 0.08, G: 0.39, B: 0.42}),
		box("rubber_plant", "living", "plant",
			geom.Vec3{X: 0.65, Y: 0, Z: 4.75}, geom.Vec3{X: 1.25, Y: 0.55, Z: 5.35},
			scene.Color{R: 0.18, G: 0.30, B: 0.12}),
		box("plant_leaves", "living", "plant",
			geom.Vec3{X: 0.55, Y: 0.55, Z: 4.65}, geom.Vec3{X: 1.35, Y: 1.55, Z: 5.45},
			scene.Color{R: 0.22, G: 0.55, B: 0.16}),

		box("bed_base", "bedroom", "bed",
			geom.Vec3{X: 8.85, Y: 0, Z: 0.42}, geom.Vec3{X: 10.75, Y: 0.48, Z: 2.48},
			scene.Color{R: 0.17, G: 0.28, B: 0.55}),
		box("bed_mattress", "bedroom", "bed",
			geom.Vec3{X: 8.95, Y: 0.48, Z: 0.52}, geom.Vec3{X: 10.65, Y: 0.68, Z: 2.38},
			scene.Color{R: 0.68, G: 0.73, B: 0.80}),
		box("bed_pillow", "bedroom", "pillow",
			geom.Vec3{X: 9.10, Y: 0.68, Z: 0.62}, geom.Vec3{X: 10.48, Y: 0.86, Z: 1.18},
			scene.Color{R: 0.82, G: 0.80, B: 0.67}),
		// This crate overlaps the left reveal of the living-room door. Its AABB
		// is intentionally retained when only its edge is visible.
		box("door_crate", "bedroom", "crate",
			geom.Vec3{X: 6.18, Y: 0, Z: 1.88}, geom.Vec3{X: 6.55, Y: 1.10, Z: 2.31},
			scene.Color{R: 0.95, G: 0.63, B: 0.12}),
		box("bedside_table", "bedroom", "table",
			geom.Vec3{X: 10.90, Y: 0, Z: 0.45}, geom.Vec3{X: 11.65, Y: 0.62, Z: 1.20},
			scene.Color{R: 0.43, G: 0.28, B: 0.16}),

		box("study_desk", "study", "desk",
			geom.Vec3{X: 10.15, Y: 0, Z: 9.50}, geom.Vec3{X: 11.72, Y: 0.78, Z: 10.55},
			scene.Color{R: 0.46, G: 0.25, B: 0.40}),
		box("study_shelf", "study", "shelf",
			geom.Vec3{X: 6.42, Y: 0, Z: 9.55}, geom.Vec3{X: 7.25, Y: 1.75, Z: 10.35},
			scene.Color{R: 0.18, G: 0.52, B: 0.32}),
	}

	return scene.New(rooms, portals, objects)
}

func FinalCamera(aspect float64) geom.Camera {
	return geom.Camera{
		Position: geom.Vec3{X: 5.00, Y: 1.62, Z: 2.75},
		Yaw:      math.Pi * 0.5,
		Pitch:    -0.025,
		FOVY:     math.Pi / 3,
		Aspect:   aspect,
		Near:     0.035,
		Far:      80,
	}
}

func DeepViewCamera(aspect float64) geom.Camera {
	return geom.Camera{
		Position: geom.Vec3{X: 6.48, Y: 1.62, Z: 4.25},
		Yaw:      0,
		Pitch:    -0.02,
		FOVY:     math.Pi / 3,
		Aspect:   aspect,
		Near:     0.035,
		Far:      80,
	}
}

func box(id, roomID, kind string, min, max geom.Vec3, color scene.Color) scene.Object {
	return scene.Object{
		ID:     id,
		RoomID: roomID,
		Kind:   kind,
		Bounds: geom.NewAABB(min, max),
		Color:  color,
	}
}
