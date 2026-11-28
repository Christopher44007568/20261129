package ldi

import (
	"image/color"
	"math"
	"sort"
)

type ellipsoid struct {
	Center Vec3
	Radii  Vec3
	Color  func(p, n Vec3) color.RGBA
}

// BuildDemoLDI ray-casts a small stylized portrait into a layered depth image.
// Every ray stores the nearest visible foreground surface followed by two
// background planes. The hidden background samples are what make disocclusion
// recovery possible after the viewpoint moves.
func BuildDemoLDI(cam Camera) *LDI {
	out := NewLDI(cam.Width, cam.Height)
	shapes := demoShapes()

	for y := 0; y < cam.Height; y++ {
		for x := 0; x < cam.Width; x++ {
			origin, dir := cam.Ray(float64(x)+0.5, float64(y)+0.5)
			layers := make([]Layer, 0, 3)

			if hit, ok := nearestShapeHit(origin, dir, shapes, cam); ok {
				layers = append(layers, Layer{
					Color: shade(hit.color, hit.normal, cam.Position.Sub(hit.point)),
					Depth: hit.depth,
				})
			}
			if p, depth, ok := planeHit(origin, dir, 420, cam); ok {
				layers = append(layers, Layer{
					Color: midgroundColor(p, depth),
					Depth: depth,
				})
			}
			if p, depth, ok := planeHit(origin, dir, 760, cam); ok {
				layers = append(layers, Layer{
					Color: fargroundColor(p),
					Depth: depth,
				})
			}

			sort.SliceStable(layers, func(i, j int) bool {
				return layers[i].Depth < layers[j].Depth
			})
			for i := range layers {
				layers[i].SourceLayer = i
			}
			out.Pixels[out.Index(x, y)] = layers
		}
	}
	return out
}

func demoShapes() []ellipsoid {
	return []ellipsoid{
		{
			Center: Vec3{X: 0, Y: -31, Z: 230},
			Radii:  Vec3{X: 55, Y: 70, Z: 64},
			Color:  headColor,
		},
		{
			Center: Vec3{X: 0, Y: -2, Z: 171},
			Radii:  Vec3{X: 12, Y: 18, Z: 20},
			Color:  noseColor,
		},
		{
			Center: Vec3{X: 0, Y: 78, Z: 242},
			Radii:  Vec3{X: 33, Y: 68, Z: 42},
			Color:  neckColor,
		},
		{
			Center: Vec3{X: 0, Y: 207, Z: 286},
			Radii:  Vec3{X: 188, Y: 122, Z: 88},
			Color:  bodyColor,
		},
	}
}

type shapeHit struct {
	depth  float64
	point  Vec3
	normal Vec3
	color  color.RGBA
}

func nearestShapeHit(origin, dir Vec3, shapes []ellipsoid, cam Camera) (shapeHit, bool) {
	best := shapeHit{depth: math.Inf(1)}
	found := false
	for _, s := range shapes {
		_, point, normal, ok := intersectEllipsoid(origin, dir, s)
		if !ok {
			continue
		}
		depth := cam.WorldToCamera(point).Z
		if depth < best.depth {
			best = shapeHit{
				depth:  depth,
				point:  point,
				normal: normal,
				color:  s.Color(point, normal),
			}
			found = true
		}
	}
	return best, found
}

// intersectEllipsoid returns the nearest entry point. Scaling the ray into the
// ellipsoid's unit-sphere space keeps the intersection exact for non-uniform
// head and shoulder shapes.
func intersectEllipsoid(origin, dir Vec3, e ellipsoid) (float64, Vec3, Vec3, bool) {
	dx := (origin.X - e.Center.X) / e.Radii.X
	dy := (origin.Y - e.Center.Y) / e.Radii.Y
	dz := (origin.Z - e.Center.Z) / e.Radii.Z
	vx := dir.X / e.Radii.X
	vy := dir.Y / e.Radii.Y
	vz := dir.Z / e.Radii.Z

	a := vx*vx + vy*vy + vz*vz
	b := 2 * (dx*vx + dy*vy + dz*vz)
	c := dx*dx + dy*dy + dz*dz - 1
	disc := b*b - 4*a*c
	if disc < 0 || a < 1e-12 {
		return 0, Vec3{}, Vec3{}, false
	}
	t := (-b - math.Sqrt(disc)) / (2 * a)
	if t <= 1e-6 {
		return 0, Vec3{}, Vec3{}, false
	}

	point := origin.Add(dir.Scale(t))
	normal := Vec3{
		X: (point.X - e.Center.X) / (e.Radii.X * e.Radii.X),
		Y: (point.Y - e.Center.Y) / (e.Radii.Y * e.Radii.Y),
		Z: (point.Z - e.Center.Z) / (e.Radii.Z * e.Radii.Z),
	}.Normalize()
	return point.Sub(origin).Length(), point, normal, true
}

func planeHit(origin, dir Vec3, planeZ float64, cam Camera) (Vec3, float64, bool) {
	if math.Abs(dir.Z) < 1e-8 {
		return Vec3{}, 0, false
	}
	t := (planeZ - origin.Z) / dir.Z
	if t <= 0 {
		return Vec3{}, 0, false
	}
	p := origin.Add(dir.Scale(t))
	depth := cam.WorldToCamera(p).Z
	return p, depth, depth > cam.Near
}

func shade(base color.RGBA, normal, toCamera Vec3) color.RGBA {
	light := Vec3{X: -0.45, Y: -0.55, Z: -0.70}.Normalize()
	lambert := math.Max(0, normal.Dot(light))
	rim := math.Pow(1-math.Max(0, normal.Dot(toCamera.Normalize())), 2)
	factor := 0.38 + 0.70*lambert + 0.10*rim
	return scaleColor(base, factor)
}

func scaleColor(c color.RGBA, factor float64) color.RGBA {
	clamp := func(v float64) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v + 0.5)
	}
	return color.RGBA{
		R: clamp(float64(c.R) * factor),
		G: clamp(float64(c.G) * factor),
		B: clamp(float64(c.B) * factor),
		A: 255,
	}
}

func headColor(p, n Vec3) color.RGBA {
	if p.Y < -64 && n.Y < -0.08 {
		return color.RGBA{R: 60, G: 47, B: 42, A: 255}
	}
	if p.Y > 17 && n.Z > 0.2 {
		return color.RGBA{R: 171, G: 116, B: 94, A: 255}
	}
	return color.RGBA{R: 218, G: 166, B: 137, A: 255}
}

func noseColor(_, _ Vec3) color.RGBA {
	return color.RGBA{R: 226, G: 173, B: 145, A: 255}
}

func neckColor(_, _ Vec3) color.RGBA {
	return color.RGBA{R: 190, G: 133, B: 109, A: 255}
}

func bodyColor(p, _ Vec3) color.RGBA {
	if p.Y < 128 {
		return color.RGBA{R: 54, G: 126, B: 132, A: 255}
	}
	return color.RGBA{R: 41, G: 97, B: 112, A: 255}
}

func midgroundColor(p Vec3, depth float64) color.RGBA {
	fade := math.Max(0, math.Min(1, (depth-420)/340))
	baseR := 76 - 30*fade
	baseG := 111 - 42*fade
	baseB := 126 - 40*fade

	gridX := math.Mod(math.Abs(p.X), 74)
	gridY := math.Mod(math.Abs(p.Y), 74)
	if gridX < 2 || gridY < 2 {
		baseR += 19
		baseG += 23
		baseB += 22
	}
	radial := math.Hypot(p.X/180, (p.Y-20)/145)
	if radial < 1 {
		baseR += 12 * (1 - radial)
		baseG += 11 * (1 - radial)
		baseB += 9 * (1 - radial)
	}
	return toRGBA(baseR, baseG, baseB)
}

func fargroundColor(p Vec3) color.RGBA {
	vignette := math.Min(1, math.Hypot(p.X/420, p.Y/300))
	r := 22 + 15*(1-vignette)
	g := 29 + 19*(1-vignette)
	b := 42 + 27*(1-vignette)
	return toRGBA(r, g, b)
}

func toRGBA(r, g, b float64) color.RGBA {
	c := color.RGBA{A: 255}
	c.R = uint8(math.Max(0, math.Min(255, r+0.5)))
	c.G = uint8(math.Max(0, math.Min(255, g+0.5)))
	c.B = uint8(math.Max(0, math.Min(255, b+0.5)))
	return c
}
