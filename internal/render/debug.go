package render

import (
	"image"
	"image/color"
	"math"
	"sort"

	"portalrender/internal/geom"
	"portalrender/internal/portal"
	"portalrender/internal/scene"
)

type planTransform struct {
	scale float64
	minX  float64
	minZ  float64
	offX  float64
	offY  float64
}

func DebugTopDown(s *scene.Scene, camera geom.Camera, result portal.Result, width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fillRect(img, image.Rect(0, 0, width, height), color.RGBA{R: 13, G: 16, B: 20, A: 255})
	transform := makePlanTransform(s, width, height)

	for _, room := range s.Rooms {
		state := stateForRoom(result, room.ID)
		rect := transform.rect(room.Bounds)
		fill := color.RGBA{R: 48, G: 51, B: 56, A: 255}
		switch state {
		case portal.Current:
			fill = color.RGBA{R: 42, G: 104, B: 102, A: 255}
		case portal.Visible:
			fill = color.RGBA{R: 49, G: 79, B: 120, A: 255}
		}
		fillRect(img, rect, fill)
	}

	visibleObjects := make(map[string]bool)
	for _, hit := range result.VisibleObjects() {
		visibleObjects[hit.ID] = true
	}
	for _, room := range result.Rooms {
		if room.State == portal.Culled {
			continue
		}
		source, ok := s.Room(room.RoomID)
		if !ok {
			continue
		}
		for _, frustum := range room.Frusta {
			footprint := frustumFootprint(frustum, source.Bounds, 1.62)
			if len(footprint) >= 3 {
				drawPolygon(img, footprint, transform, color.RGBA{R: 230, G: 224, B: 160, A: 42})
			}
		}
	}

	for _, room := range s.Rooms {
		for _, object := range s.ObjectsForRoom(room.ID) {
			rect := transform.rect(object.Bounds)
			if visibleObjects[object.ID] {
				c := toRGBA(object.Color)
				fillRect(img, rect, color.RGBA{R: c.R, G: c.G, B: c.B, A: 255})
			} else {
				outlineRect(img, rect, color.RGBA{R: 82, G: 84, B: 90, A: 255}, 1)
			}
		}
	}

	usedPortals := make(map[string]bool)
	for _, use := range result.PortalUses {
		usedPortals[use.PortalID] = true
	}
	for _, door := range s.Portals {
		c := color.RGBA{R: 92, G: 95, B: 102, A: 255}
		if usedPortals[door.ID] {
			c = color.RGBA{R: 255, G: 203, B: 64, A: 255}
		}
		drawPortal(img, transform, door, c)
	}
	for _, room := range s.Rooms {
		outlineRect(img, transform.rect(room.Bounds), color.RGBA{R: 220, G: 220, B: 210, A: 255}, 2)
	}
	drawCamera(img, transform, camera)
	return img
}

func makePlanTransform(s *scene.Scene, width, height int) planTransform {
	minX, minZ := math.Inf(1), math.Inf(1)
	maxX, maxZ := math.Inf(-1), math.Inf(-1)
	for _, room := range s.Rooms {
		minX = math.Min(minX, room.Bounds.Min.X)
		minZ = math.Min(minZ, room.Bounds.Min.Z)
		maxX = math.Max(maxX, room.Bounds.Max.X)
		maxZ = math.Max(maxZ, room.Bounds.Max.Z)
	}
	padding := 34.0
	scale := math.Min(
		(float64(width)-2*padding)/math.Max(maxX-minX, 1e-6),
		(float64(height)-2*padding)/math.Max(maxZ-minZ, 1e-6),
	)
	usedW := (maxX - minX) * scale
	usedH := (maxZ - minZ) * scale
	return planTransform{
		scale: scale,
		minX:  minX,
		minZ:  minZ,
		offX:  (float64(width) - usedW) * 0.5,
		offY:  (float64(height) - usedH) * 0.5,
	}
}

func (t planTransform) point(p geom.Vec3) image.Point {
	return image.Pt(
		int(math.Round(t.offX+(p.X-t.minX)*t.scale)),
		int(math.Round(t.offY+(p.Z-t.minZ)*t.scale)),
	)
}

func (t planTransform) rect(b geom.AABB) image.Rectangle {
	a := t.point(b.Min)
	c := t.point(b.Max)
	return image.Rect(a.X, a.Y, c.X, c.Y)
}

func stateForRoom(result portal.Result, roomID string) portal.RoomState {
	for _, room := range result.Rooms {
		if room.RoomID == roomID {
			return room.State
		}
	}
	return portal.Culled
}

func frustumFootprint(frustum geom.Frustum, bounds geom.AABB, y float64) []geom.Vec3 {
	poly := []geom.Vec3{
		{X: bounds.Min.X, Y: y, Z: bounds.Min.Z},
		{X: bounds.Max.X, Y: y, Z: bounds.Min.Z},
		{X: bounds.Max.X, Y: y, Z: bounds.Max.Z},
		{X: bounds.Min.X, Y: y, Z: bounds.Max.Z},
	}
	for _, plane := range frustum.Planes {
		poly = clipPlanarPolygon(poly, plane)
		if len(poly) < 3 {
			return nil
		}
	}
	return poly
}

func clipPlanarPolygon(poly []geom.Vec3, plane geom.Plane) []geom.Vec3 {
	if len(poly) == 0 {
		return nil
	}
	result := make([]geom.Vec3, 0, len(poly)+1)
	previous := poly[len(poly)-1]
	previousDistance := plane.Distance(previous)
	previousInside := previousDistance >= -1e-7
	for _, current := range poly {
		currentDistance := plane.Distance(current)
		currentInside := currentDistance >= -1e-7
		if currentInside != previousInside {
			denominator := previousDistance - currentDistance
			if math.Abs(denominator) > 1e-12 {
				t := previousDistance / denominator
				result = append(result, geom.Lerp(previous, current, t))
			}
		}
		if currentInside {
			result = append(result, current)
		}
		previous = current
		previousDistance = currentDistance
		previousInside = currentInside
	}
	return result
}

func drawPolygon(img *image.RGBA, polygon []geom.Vec3, transform planTransform, c color.RGBA) {
	if len(polygon) < 3 {
		return
	}
	points := make([]image.Point, len(polygon))
	minY, maxY := math.MaxInt, math.MinInt
	for i, vertex := range polygon {
		points[i] = transform.point(vertex)
		if points[i].Y < minY {
			minY = points[i].Y
		}
		if points[i].Y > maxY {
			maxY = points[i].Y
		}
	}
	if minY < 0 {
		minY = 0
	}
	if maxY >= img.Bounds().Dy() {
		maxY = img.Bounds().Dy() - 1
	}
	for y := minY; y <= maxY; y++ {
		scanY := float64(y) + 0.5
		intersections := make([]float64, 0, len(points))
		for i, a := range points {
			b := points[(i+1)%len(points)]
			if (float64(a.Y) <= scanY && float64(b.Y) > scanY) ||
				(float64(b.Y) <= scanY && float64(a.Y) > scanY) {
				t := (scanY - float64(a.Y)) / float64(b.Y-a.Y)
				intersections = append(intersections, float64(a.X)+float64(b.X-a.X)*t)
			}
		}
		sort.Float64s(intersections)
		for i := 0; i+1 < len(intersections); i += 2 {
			start := int(math.Ceil(intersections[i] - 0.5))
			end := int(math.Floor(intersections[i+1] - 0.5))
			for x := start; x <= end; x++ {
				blendPixel(img, x, y, c)
			}
		}
	}
}

func fillRect(img *image.RGBA, rect image.Rectangle, c color.RGBA) {
	rect = rect.Intersect(img.Bounds())
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func outlineRect(img *image.RGBA, rect image.Rectangle, c color.RGBA, thickness int) {
	drawLine(img, rect.Min, image.Pt(rect.Max.X-1, rect.Min.Y), c, thickness)
	drawLine(img, image.Pt(rect.Max.X-1, rect.Min.Y), image.Pt(rect.Max.X-1, rect.Max.Y-1), c, thickness)
	drawLine(img, image.Pt(rect.Max.X-1, rect.Max.Y-1), image.Pt(rect.Min.X, rect.Max.Y-1), c, thickness)
	drawLine(img, image.Pt(rect.Min.X, rect.Max.Y-1), rect.Min, c, thickness)
}

func drawPortal(img *image.RGBA, transform planTransform, door scene.Portal, c color.RGBA) {
	var a, b geom.Vec3
	if door.Axis == scene.AxisX {
		a = geom.Vec3{X: door.Plane, Z: door.U0}
		b = geom.Vec3{X: door.Plane, Z: door.U1}
	} else {
		a = geom.Vec3{X: door.U0, Z: door.Plane}
		b = geom.Vec3{X: door.U1, Z: door.Plane}
	}
	drawLine(img, transform.point(a), transform.point(b), c, 5)
}

func drawCamera(img *image.RGBA, transform planTransform, camera geom.Camera) {
	center := transform.point(camera.Position)
	direction := geom.Vec3{X: math.Sin(camera.Yaw), Z: math.Cos(camera.Yaw)}
	tip := transform.point(camera.Position.Add(direction.Mul(1.15)))
	drawLine(img, center, tip, color.RGBA{R: 255, G: 86, B: 72, A: 255}, 3)
	drawDisc(img, center, 7, color.RGBA{R: 255, G: 86, B: 72, A: 255})
	drawDisc(img, center, 3, color.RGBA{R: 255, G: 232, B: 210, A: 255})
}

func drawDisc(img *image.RGBA, center image.Point, radius int, c color.RGBA) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				setPixel(img, center.X+x, center.Y+y, c)
			}
		}
	}
}

func drawLine(img *image.RGBA, a, b image.Point, c color.RGBA, thickness int) {
	dx := int(math.Abs(float64(b.X - a.X)))
	dy := -int(math.Abs(float64(b.Y - a.Y)))
	sx, sy := -1, -1
	if a.X < b.X {
		sx = 1
	}
	if a.Y < b.Y {
		sy = 1
	}
	err := dx + dy
	for {
		drawDisc(img, a, thickness/2, c)
		if a == b {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			a.X += sx
		}
		if e2 <= dx {
			err += dx
			a.Y += sy
		}
	}
}

func blendPixel(img *image.RGBA, x, y int, c color.RGBA) {
	if !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	dst := img.RGBAAt(x, y)
	alpha := float64(c.A) / 255
	img.SetRGBA(x, y, color.RGBA{
		R: uint8(float64(c.R)*alpha + float64(dst.R)*(1-alpha)),
		G: uint8(float64(c.G)*alpha + float64(dst.G)*(1-alpha)),
		B: uint8(float64(c.B)*alpha + float64(dst.B)*(1-alpha)),
		A: 255,
	})
}

func setPixel(img *image.RGBA, x, y int, c color.RGBA) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetRGBA(x, y, c)
	}
}
