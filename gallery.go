package main

import "math"

// Gallery dimensions shared by scene, probes and camera path.
const (
	gallInnerR = 3.4  // inner wall radius
	gallOuterR = 8.0  // outer wall radius
	gallHeight = 3.0  // ceiling height
	pathRadius = 6.15 // camera ring path radius
	eyeHeight  = 1.5
)

// buildScene constructs the annular indoor gallery.
func buildScene() *Scene {
	sc := &Scene{Amb: rgb(0.10, 0.10, 0.11)}

	// Floor: reflective stone annulus with concentric bands.
	sc.Solids = append(sc.Solids, Solid{
		Kind: SPlane, Y: 0, RMin: gallInnerR, RMax: gallOuterR,
		Mat: Material{Albedo: rgb(0.5, 0.42, 0.33), Reflect: 0.55},
		Tex: func(p Vec3, base Vec3) Vec3 {
			r := math.Hypot(p.X, p.Z)
			band := 0.5 + 0.5*math.Sin(r*5.0)
			sector := 0.5 + 0.5*math.Sin(math.Atan2(p.Z, p.X)*24)
			tone := 0.58 + 0.42*band*sector
			return base.Scale(tone)
		},
	})

	// Ceiling: dark, slightly reflective.
	sc.Solids = append(sc.Solids, Solid{
		Kind: SPlane, Y: gallHeight, RMin: 0, RMax: gallOuterR,
		Mat: Material{Albedo: rgb(0.10, 0.10, 0.11), Reflect: 0.08},
	})

	// Outer wall: vertical alternating panels.
	sc.Solids = append(sc.Solids, Solid{
		Kind: SCylinder, Rad: gallOuterR, Y0: 0, Y1: gallHeight, In: true,
		Mat: Material{Albedo: rgb(0.72, 0.70, 0.60), Reflect: 0.18},
		Tex: func(p Vec3, base Vec3) Vec3 {
			a := math.Atan2(p.Z, p.X)
			stripe := math.Mod(a/math.Pi*18+36, 2)
			if stripe < 1 {
				return rgb(0.78, 0.75, 0.64)
			}
			return rgb(0.24, 0.29, 0.27)
		},
	})

	// Inner wall: warm wood tone with vertical ribs.
	sc.Solids = append(sc.Solids, Solid{
		Kind: SCylinder, Rad: gallInnerR, Y0: 0, Y1: gallHeight, In: false,
		Mat: Material{Albedo: rgb(0.42, 0.33, 0.24), Reflect: 0.12},
		Tex: func(p Vec3, base Vec3) Vec3 {
			a := math.Atan2(p.Z, p.X)
			rib := 0.8 + 0.2*math.Sin(a*36)
			return base.Scale(rib)
		},
	})

	// Art panels on the outer wall, alternating orange / cyan.
	panelCols := []Vec3{rgb(0.95, 0.52, 0.28), rgb(0.35, 0.82, 0.88)}
	for i := 0; i < 9; i++ {
		a := float64(i)*2*math.Pi/9 + 0.35
		r := gallOuterR - 0.45
		c := V(r*math.Cos(a), 1.05, r*math.Sin(a))
		tan := V(-math.Sin(a), 0, math.Cos(a))
		sc.Solids = append(sc.Solids, Solid{
			Kind:   SQuad,
			Corner: c.Sub(tan.Scale(0.55)),
			U:      tan.Scale(1.1),
			Vv:     V(0, 1.15, 0),
			Mat: Material{
				Albedo:  panelCols[i%2],
				Reflect: 0.06,
				Emit:    panelCols[i%2].Scale(0.22),
			},
		})
	}

	// Smaller panels on the inner wall.
	for i := 0; i < 6; i++ {
		a := float64(i)*2*math.Pi/6 + 1.1
		r := gallInnerR + 0.35
		c := V(r*math.Cos(a), 1.15, r*math.Sin(a))
		tan := V(-math.Sin(a), 0, math.Cos(a))
		sc.Solids = append(sc.Solids, Solid{
			Kind:   SQuad,
			Corner: c.Sub(tan.Scale(0.4)),
			U:      tan.Scale(0.8),
			Vv:     V(0, 0.9, 0),
			Mat: Material{
				Albedo:  panelCols[(i+1)%2],
				Reflect: 0.06,
				Emit:    panelCols[(i+1)%2].Scale(0.18),
			},
		})
	}

	// Emissive ceiling light strips along the ring.
	for i := 0; i < 10; i++ {
		a := float64(i) * 2 * math.Pi / 10
		r := 5.6
		c := V(r*math.Cos(a), gallHeight-0.01, r*math.Sin(a))
		tan := V(-math.Sin(a), 0, math.Cos(a))
		sc.Solids = append(sc.Solids, Solid{
			Kind:   SQuad,
			Corner: c.Sub(tan.Scale(0.7)),
			U:      tan.Scale(1.4),
			Vv:     V(0.22*math.Cos(a), 0, 0.22*math.Sin(a)),
			Mat:    Material{Albedo: rgb(1, 1, 1), Emit: rgb(4.5, 4.3, 3.9)},
		})
		lp := V(r*math.Cos(a), gallHeight-0.35, r*math.Sin(a))
		sc.Lights = append(sc.Lights, PointLight{Pos: lp, Color: rgb(1.0, 0.9, 0.75).Scale(3.2)})
	}

	// A few pedestals for occlusion interest.
	for i, a := range []float64{0.9, 2.6, 4.4} {
		r := 4.6
		c := V(r*math.Cos(a), 0, r*math.Sin(a))
		sc.Solids = append(sc.Solids, Solid{
			Kind: SBox,
			Min:  c.Add(V(-0.3, 0, -0.3)),
			Max:  c.Add(V(0.3, 0.9+0.15*float64(i), 0.3)),
			Mat:  Material{Albedo: rgb(0.6, 0.58, 0.55), Reflect: 0.3},
		})
	}

	return sc
}

// envMap is the procedural environment fallback (never through-wall).
func envMap(d Vec3) Vec3 {
	t := 0.5 + 0.5*d.Y
	sky := rgb(0.16, 0.19, 0.24).Lerp(rgb(0.55, 0.60, 0.66), t)
	horizon := math.Exp(-math.Abs(d.Y) * 6)
	sky = sky.Add(rgb(0.45, 0.32, 0.18).Scale(horizon * 0.5))
	key := math.Max(0, d.Dot(V(0.3, 0.7, 0.4).Norm()))
	sky = sky.Add(rgb(1, 0.95, 0.85).Scale(math.Pow(key, 24) * 1.4))
	return sky
}
