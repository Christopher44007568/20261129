package render

import (
	"image"
	"image/color"
	"math"

	"portalrender/internal/geom"
	"portalrender/internal/scene"
)

type screenVertex struct {
	X, Y float64
	InvZ float64
}

type Raster struct {
	Camera geom.Camera
	Image  *image.RGBA
	Width  int
	Height int

	depth   []float64
	forward geom.Vec3
	right   geom.Vec3
	up      geom.Vec3
	focal   float64
	near    float64
	centerX float64
	centerY float64
}

func NewRaster(camera geom.Camera, width, height int) *Raster {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	camera.Aspect = float64(width) / float64(height)
	forward, right, up := camera.Basis()
	r := &Raster{
		Camera:  camera,
		Image:   image.NewRGBA(image.Rect(0, 0, width, height)),
		Width:   width,
		Height:  height,
		depth:   make([]float64, width*height),
		forward: forward,
		right:   right,
		up:      up,
		focal:   (float64(height) * 0.5) / math.Tan(camera.FOVY*0.5),
		near:    math.Max(camera.Near, 1e-4),
		centerX: float64(width) * 0.5,
		centerY: float64(height) * 0.5,
	}
	for i := range r.depth {
		r.depth[i] = math.Inf(1)
	}
	r.clear(scene.Color{R: 0.035, G: 0.045, B: 0.055})
	return r
}

func (r *Raster) clear(background scene.Color) {
	c := toRGBA(background)
	for y := 0; y < r.Height; y++ {
		for x := 0; x < r.Width; x++ {
			r.Image.SetRGBA(x, y, c)
		}
	}
}

func (r *Raster) toCamera(point geom.Vec3) geom.CameraPoint {
	d := point.Sub(r.Camera.Position)
	return geom.CameraPoint{
		X: geom.Dot(d, r.right),
		Y: geom.Dot(d, r.up),
		Z: geom.Dot(d, r.forward),
	}
}

func (r *Raster) project(point geom.CameraPoint) screenVertex {
	invZ := 1 / point.Z
	return screenVertex{
		X:    r.centerX + point.X*r.focal*invZ,
		Y:    r.centerY - point.Y*r.focal*invZ,
		InvZ: invZ,
	}
}

func (r *Raster) Triangle(a, b, c geom.Vec3, base scene.Color, normal geom.Vec3) {
	poly := []geom.CameraPoint{
		r.toCamera(a),
		r.toCamera(b),
		r.toCamera(c),
	}
	poly = clipNear(poly, r.near)
	if len(poly) < 3 {
		return
	}
	shaded := shade(base, normal)
	rgba := toRGBA(shaded)
	first := r.project(poly[0])
	for i := 1; i+1 < len(poly); i++ {
		r.rasterTriangle(first, r.project(poly[i]), r.project(poly[i+1]), rgba)
	}
}

func clipNear(poly []geom.CameraPoint, near float64) []geom.CameraPoint {
	if len(poly) == 0 {
		return nil
	}
	result := make([]geom.CameraPoint, 0, len(poly)+1)
	previous := poly[len(poly)-1]
	previousInside := previous.Z >= near
	for _, current := range poly {
		currentInside := current.Z >= near
		if currentInside != previousInside {
			t := (near - previous.Z) / (current.Z - previous.Z)
			result = append(result, geom.CameraPoint{
				X: previous.X + (current.X-previous.X)*t,
				Y: previous.Y + (current.Y-previous.Y)*t,
				Z: near,
			})
		}
		if currentInside {
			result = append(result, current)
		}
		previous = current
		previousInside = currentInside
	}
	return result
}

func (r *Raster) rasterTriangle(a, b, c screenVertex, rgba color.RGBA) {
	area := edge(a, b, c)
	if math.Abs(area) < 1e-9 {
		return
	}
	minX := int(math.Floor(math.Min(a.X, math.Min(b.X, c.X))))
	maxX := int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X))))
	minY := int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y))))
	maxY := int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= r.Width {
		maxX = r.Width - 1
	}
	if maxY >= r.Height {
		maxY = r.Height - 1
	}
	const epsilon = -1e-9
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			p := screenVertex{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			w0 := edge(b, c, p) / area
			w1 := edge(c, a, p) / area
			w2 := 1 - w0 - w1
			if w0 < epsilon || w1 < epsilon || w2 < epsilon {
				continue
			}
			invZ := w0*a.InvZ + w1*b.InvZ + w2*c.InvZ
			if invZ <= 0 {
				continue
			}
			depth := 1 / invZ
			index := y*r.Width + x
			if depth >= r.depth[index]-1e-6 {
				continue
			}
			r.depth[index] = depth
			r.Image.SetRGBA(x, y, rgba)
		}
	}
}

func edge(a, b, p screenVertex) float64 {
	return (p.X-a.X)*(b.Y-a.Y) - (p.Y-a.Y)*(b.X-a.X)
}

func shade(base scene.Color, normal geom.Vec3) scene.Color {
	light := geom.Vec3{X: -0.42, Y: 0.84, Z: 0.34}.Normalized()
	diffuse := math.Abs(geom.Dot(normal.Normalized(), light))
	intensity := 0.54 + 0.46*diffuse
	return scene.Color{
		R: base.R * intensity,
		G: base.G * intensity,
		B: base.B * intensity,
	}.Clamp()
}

func toRGBA(c scene.Color) color.RGBA {
	c = c.Clamp()
	return color.RGBA{
		R: uint8(c.R*255 + 0.5),
		G: uint8(c.G*255 + 0.5),
		B: uint8(c.B*255 + 0.5),
		A: 255,
	}
}
