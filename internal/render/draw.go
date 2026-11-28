package render

import (
	"image"

	"portalrender/internal/geom"
	"portalrender/internal/portal"
	"portalrender/internal/scene"
)

var (
	wallColor    = scene.Color{R: 0.76, G: 0.72, B: 0.63}
	ceilingColor = scene.Color{R: 0.68, G: 0.70, B: 0.68}
)

func RenderScene(s *scene.Scene, camera geom.Camera, result portal.Result, width, height int) *image.RGBA {
	r := NewRaster(camera, width, height)
	visible := result.VisibleRoomIDs()

	for _, room := range s.Rooms {
		if !visible[room.ID] {
			continue
		}
		drawRoomSurfaces(r, room)
	}
	for _, wall := range s.BuildWalls() {
		if !anyVisible(wall.Rooms, visible) {
			continue
		}
		drawBox(r, wall.Bounds, wallColor)
	}
	for _, object := range result.VisibleObjects() {
		drawBox(r, object.Bounds, object.Color)
	}
	return r.Image
}

func drawRoomSurfaces(r *Raster, room scene.Room) {
	b := room.Bounds
	floorY := b.Min.Y + 0.003
	ceilingY := b.Max.Y - 0.003
	drawQuad(r,
		geom.Vec3{X: b.Min.X, Y: floorY, Z: b.Min.Z},
		geom.Vec3{X: b.Max.X, Y: floorY, Z: b.Min.Z},
		geom.Vec3{X: b.Max.X, Y: floorY, Z: b.Max.Z},
		geom.Vec3{X: b.Min.X, Y: floorY, Z: b.Max.Z},
		room.Color, geom.Vec3{Y: 1},
	)
	drawQuad(r,
		geom.Vec3{X: b.Min.X, Y: ceilingY, Z: b.Max.Z},
		geom.Vec3{X: b.Max.X, Y: ceilingY, Z: b.Max.Z},
		geom.Vec3{X: b.Max.X, Y: ceilingY, Z: b.Min.Z},
		geom.Vec3{X: b.Min.X, Y: ceilingY, Z: b.Min.Z},
		ceilingColor, geom.Vec3{Y: -1},
	)
}

func drawBox(r *Raster, b geom.AABB, c scene.Color) {
	min, max := b.Min, b.Max
	drawQuad(r,
		geom.Vec3{X: max.X, Y: min.Y, Z: min.Z},
		geom.Vec3{X: max.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: min.Z},
		c, geom.Vec3{X: 1},
	)
	drawQuad(r,
		geom.Vec3{X: min.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: min.X, Y: min.Y, Z: min.Z},
		geom.Vec3{X: min.X, Y: max.Y, Z: min.Z},
		geom.Vec3{X: min.X, Y: max.Y, Z: max.Z},
		c, geom.Vec3{X: -1},
	)
	drawQuad(r,
		geom.Vec3{X: min.X, Y: max.Y, Z: min.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: min.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: max.Z},
		geom.Vec3{X: min.X, Y: max.Y, Z: max.Z},
		c, geom.Vec3{Y: 1},
	)
	drawQuad(r,
		geom.Vec3{X: min.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: min.Y, Z: min.Z},
		geom.Vec3{X: min.X, Y: min.Y, Z: min.Z},
		c, geom.Vec3{Y: -1},
	)
	drawQuad(r,
		geom.Vec3{X: min.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: min.Y, Z: max.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: max.Z},
		geom.Vec3{X: min.X, Y: max.Y, Z: max.Z},
		c, geom.Vec3{Z: 1},
	)
	drawQuad(r,
		geom.Vec3{X: max.X, Y: min.Y, Z: min.Z},
		geom.Vec3{X: min.X, Y: min.Y, Z: min.Z},
		geom.Vec3{X: min.X, Y: max.Y, Z: min.Z},
		geom.Vec3{X: max.X, Y: max.Y, Z: min.Z},
		c, geom.Vec3{Z: -1},
	)
}

func drawQuad(r *Raster, a, b, c, d geom.Vec3, col scene.Color, normal geom.Vec3) {
	r.Triangle(a, b, c, col, normal)
	r.Triangle(a, c, d, col, normal)
}

func anyVisible(roomIDs []string, visible map[string]bool) bool {
	for _, roomID := range roomIDs {
		if visible[roomID] {
			return true
		}
	}
	return false
}
