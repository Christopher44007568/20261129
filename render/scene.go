package render

import "math"

// Light is a directional studio light with an angular soft radius.
type Light struct {
	Dir       Vec3
	Color     Vec3
	Intensity float64
	Radius    float64
}

// Platform is a thin cylindrical display plinth.
type Platform struct {
	Center Vec3
	Radius float64
	TopY   float64
}

// Scene holds all intersectable objects and shading environment.
type Scene struct {
	Spheres   []*Sphere
	Platforms []*Platform
	Lights    []Light
	Ambient   Vec3
	GroundY   float64
}

// Hit records the closest intersection along a ray.
type Hit struct {
	T        float64
	Point    Vec3
	Normal   Vec3
	Mat      Material
	Sphere   *Sphere
	Platform *Platform
	Fog      float64
	FogColor Vec3
}

func (sc *Scene) trace(origin, dir Vec3) (*Hit, bool) {
	best := math.MaxFloat64
	var out *Hit

	for _, sp := range sc.Spheres {
		if t, ok := sp.intersect(origin, dir); ok && t < best {
			point := origin.Add(dir.Scale(t))
			normal := point.Sub(sp.Center).Scale(1 / sp.Radius).Norm()
			mat := sp.sample(point, normal)
			best = t
			out = &Hit{T: t, Point: point, Normal: normal, Mat: mat, Sphere: sp}
		}
	}

	// Ground plane.
	if dir.Y < -1e-8 {
		t := (sc.GroundY - origin.Y) / dir.Y
		if t > 1e-4 && t < best {
			point := origin.Add(dir.Scale(t))
			// Match the sky color exactly at the geometric horizon, then add
			// distance fog so the far floor dissolves into the backdrop.
			// Fog target uses the horizontalized direction: at the geometric
			// horizon the floor ray is effectively horizontal, and the sky
			// band is pinned to the same color in environment().
			env := sc.environment(Vec3{dir.X, 0, dir.Z}.Norm())
			floorMat := Material{
				Albedo:    env.Scale(0.85),
				Rough:     0.62,
				Metalness: 0.18,
			}
			h := &Hit{T: t, Point: point, Normal: Vec3{0, 1, 0}, Mat: floorMat}
			// Reach full fog before the geometric horizon so no shading seam
			// remains where floor rays become nearly grazing. Horizontal
			// distance avoids underestimating grazing-ray travel length.
			hDist := math.Hypot(point.X-origin.X, point.Z-origin.Z)
			// Keep the nearby cyc floor solid; only dissolve it far away.
			h.Fog = clampf((hDist-6)/30, 0, 1)
			h.FogColor = env
			best = t
			out = h
		}
	}

	for _, pl := range sc.Platforms {
		if t, ok := intersectCylinder(origin, dir, pl); ok && t < best {
			point := origin.Add(dir.Scale(t))
			normal := cylinderNormal(point, pl)
			best = t
			out = &Hit{T: t, Point: point, Normal: normal, Platform: pl,
				Mat: Material{Albedo: Vec3{0.13, 0.135, 0.15}, Rough: 0.5, Metalness: 0.35}}
		}
	}
	return out, out != nil
}

// shadowed traces a ray toward the light and returns true on occlusion.
func (sc *Scene) shadowed(origin, lightDir Vec3, maxDist float64) bool {
	for _, sp := range sc.Spheres {
		if t, ok := sp.intersect(origin, lightDir); ok && t < maxDist {
			return true
		}
	}
	for _, pl := range sc.Platforms {
		if t, ok := intersectCylinder(origin, lightDir, pl); ok && t < maxDist {
			return true
		}
	}
	return false
}

func intersectCylinder(origin, dir Vec3, pl *Platform) (float64, bool) {
	const thickness = 0.06
	bottom := pl.TopY - thickness
	best := math.MaxFloat64

	// Top cap.
	if dir.Y < -1e-8 {
		t := (pl.TopY - origin.Y) / dir.Y
		p := origin.Add(dir.Scale(t))
		if t > 1e-4 && horizontalDist(p, pl.Center) <= pl.Radius && t < best {
			best = t
		}
	}
	// Side wall.
	ox, oz := origin.X-pl.Center.X, origin.Z-pl.Center.Z
	a := dir.X*dir.X + dir.Z*dir.Z
	if a > 1e-12 {
		b := 2 * (ox*dir.X + oz*dir.Z)
		c := ox*ox + oz*oz - pl.Radius*pl.Radius
		if disc := b*b - 4*a*c; disc >= 0 {
			sq := math.Sqrt(disc)
			for _, t := range []float64{(-b - sq) / (2 * a), (-b + sq) / (2 * a)} {
				if t > 1e-4 && t < best {
					p := origin.Add(dir.Scale(t))
					if p.Y <= pl.TopY+1e-5 && p.Y >= bottom {
						best = t
					}
				}
			}
		}
	}
	// Bottom cap.
	if dir.Y > 1e-8 {
		t := (bottom - origin.Y) / dir.Y
		p := origin.Add(dir.Scale(t))
		if t > 1e-4 && horizontalDist(p, pl.Center) <= pl.Radius && t < best {
			best = t
		}
	}
	if best == math.MaxFloat64 {
		return 0, false
	}
	return best, true
}

func horizontalDist(p, c Vec3) float64 {
	dx, dz := p.X-c.X, p.Z-c.Z
	return math.Sqrt(dx*dx + dz*dz)
}

func cylinderNormal(p Vec3, pl *Platform) Vec3 {
	const thickness = 0.06
	if math.Abs(p.Y-pl.TopY) < 1e-4 {
		return Vec3{0, 1, 0}
	}
	if math.Abs(p.Y-(pl.TopY-thickness)) < 1e-4 {
		return Vec3{0, -1, 0}
	}
	dx, dz := p.X-pl.Center.X, p.Z-pl.Center.Z
	return Vec3{dx, 0, dz}.Norm()
}
