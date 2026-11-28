package main

import "math"

// Material describes surface response. Reflective surfaces sample the
// parallax-corrected cubemap; Tint colors the reflection (metals).
type Material struct {
	Color        Vec3
	Emissive     Vec3
	Tint         Vec3
	Reflectivity float64
	Roughness    float64
	F0           float64
}

type Hit struct {
	T   float64
	P   Vec3
	N   Vec3
	Mat Material
}

type sphere struct {
	C   Vec3
	R   float64
	Mat Material
}

// Scene is a closed room: striped walls, tiled glossy floor, an emissive
// window on the +X wall, and three reflective spheres.
type Scene struct {
	RoomMin, RoomMax   Vec3
	ProxyMin, ProxyMax Vec3
	ProbeCenter        Vec3
	Spheres            []sphere
	Lights             []pointLight
	Ambient            Vec3
}

type pointLight struct {
	Pos   Vec3
	Color Vec3
}

func NewScene() *Scene {
	sc := &Scene{
		RoomMin: V(-5, 0, -3.5),
		RoomMax: V(5, 5, 5.2),
		// Proxy box: center (0, 2.35, 0.6), half extent (4.55, 2.1, 3.6).
		ProxyMin:    V(-4.55, 0.25, -3.0),
		ProxyMax:    V(4.55, 4.45, 4.2),
		ProbeCenter: V(0, 2.35, 0.6),
		Ambient:     V(0.13, 0.135, 0.14),
	}
	sc.Lights = []pointLight{
		{V(2.2, 3.0, -1.6), V(26, 25, 23)},     // key, in front of the window
		{V(-3.0, 4.4, 2.6), V(11.9, 12.6, 14)}, // cool ceiling fill
	}
	sc.Spheres = []sphere{
		{V(0, 1.35, -0.3), 1.05, Material{Color: V(0.02, 0.02, 0.02), Tint: V(1, 1, 1), Reflectivity: 1, Roughness: 0.02, F0: 0.9}},
		{V(-2.3, 0.95, 0.5), 0.95, Material{Color: V(0.02, 0.05, 0.05), Tint: V(0.6, 0.9, 0.85), Reflectivity: 0.95, Roughness: 0.05, F0: 0.4}},
		{V(2.35, 0.8, 0.9), 0.8, Material{Color: V(0.05, 0.03, 0.02), Tint: V(0.98, 0.65, 0.38), Reflectivity: 1, Roughness: 0.04, F0: 0.7}},
	}
	return sc
}

var stripePalette = []Vec3{
	V(0.72, 0.87, 0.79), // mint
	V(0.94, 0.89, 0.78), // cream
	V(0.93, 0.76, 0.74), // pink
	V(0.78, 0.84, 0.70), // sage
	V(0.70, 0.81, 0.88), // pale blue
}

func stripes(coord float64) Vec3 {
	i := int(math.Floor(coord / 0.85))
	m := i % len(stripePalette)
	if m < 0 {
		m += len(stripePalette)
	}
	return stripePalette[m]
}

// floorMaterial builds the tiled floor material: white tiles with grout
// lines, alternating glossiness per tile to show roughness filtering.
func floorMaterial(p Vec3) Material {
	fx := p.X - math.Floor(p.X)
	fz := p.Z - math.Floor(p.Z)
	const grout = 0.03
	if fx < grout || fx > 1-grout || fz < grout || fz > 1-grout {
		return Material{Color: V(0.5, 0.5, 0.53), Tint: V(1, 1, 1), Reflectivity: 0.15, Roughness: 0.45, F0: 0.04}
	}
	tile := (int(math.Floor(p.X)) + int(math.Floor(p.Z))) & 1
	if tile == 0 {
		return Material{Color: V(0.94, 0.93, 0.90), Tint: V(1, 1, 1), Reflectivity: 0.45, Roughness: 0.05, F0: 0.04}
	}
	return Material{Color: V(0.86, 0.85, 0.82), Tint: V(1, 1, 1), Reflectivity: 0.45, Roughness: 0.3, F0: 0.04}
}

// windowMaterial handles the -Z back wall: emissive sky panel with dark frame
// and vertical bars, striped wallpaper elsewhere.
func windowMaterial(p Vec3) Material {
	const y0, y1 = 1.8, 3.8
	const x0, x1 = 1.2, 3.4
	if p.Y > y0 && p.Y < y1 && p.X > x0 && p.X < x1 {
		const frame = 0.14
		if p.Y < y0+frame || p.Y > y1-frame || p.X < x0+frame || p.X > x1-frame {
			return Material{Color: V(0.22, 0.22, 0.24)}
		}
		for _, bx := range []float64{1.75, 2.3, 2.85} {
			if math.Abs(p.X-bx) < 0.045 {
				return Material{Color: V(0.25, 0.25, 0.28)}
			}
		}
		return Material{Emissive: V(2.6, 3.0, 3.4)}
	}
	return Material{Color: stripes(p.X)}
}

func (sc *Scene) wallMaterial(axis int, p Vec3) Material {
	switch axis {
	case 0: // floor
		return floorMaterial(p)
	case 1: // ceiling
		return Material{Color: V(0.9, 0.89, 0.86)}
	case 2: // -X wall
		return Material{Color: stripes(p.Z)}
	case 3: // +X wall
		return Material{Color: stripes(p.Z)}
	case 4: // -Z wall (window)
		return windowMaterial(p)
	case 5: // +Z wall
		return Material{Color: stripes(p.X)}
	default:
		return Material{Color: stripes(p.X)}
	}
}
