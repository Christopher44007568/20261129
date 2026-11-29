package main

import "math"

// Scene bundles one gem with all inclusions and its host medium.
type Scene struct {
	Name    string
	Gem     *Polyhedron
	Objects []Object
}

func buildScenes() []Scene {
	// 1. Clean aquamarine: faint blue absorption, no inclusions.
	cleanMedium := &Medium{
		Name: "aquamarine",
		IOR:  1.58,
		// Absorb red most, blue least: transmitted light is cyan-blue.
		Sigma: Vec3{0.5, 0.2, 0.06},
	}
	cleanGem := BrilliantCut(cleanMedium)

	// 2. Included hessonite garnet: warm body colour plus a population of
	// discrete inclusions (needles, blobs, bubbles, a mini crystal).
	hostMedium := &Medium{
		Name:  "hessonite",
		IOR:   1.62,
		Sigma: Vec3{0.16, 0.5, 1.15},
	}
	hostGem := BrilliantCut(hostMedium)
	included := Scene{
		Name:    "included",
		Gem:     hostGem,
		Objects: includedObjects(hostMedium),
	}

	// 3. Pleochroic andalusite: three distinct absorption curves along
	// the optical axes, plus subtle concentric colour zoning.
	pleoMedium := &Medium{
		Name: "andalusite",
		IOR:  1.64,
		Pleo: true,
		// Greenish / golden / reddish brown axes.
		SigX: Vec3{0.15, 0.45, 0.85},
		SigY: Vec3{0.7, 0.48, 0.2},
		SigZ: Vec3{0.35, 0.7, 0.5},
		Zone: func(p Vec3) float64 {
			r := math.Hypot(p.X, p.Z)
			return 0.75 + 0.25*math.Sin(r*7.0+p.Y*3.0)
		},
	}
	pleoGem := BrilliantCut(pleoMedium)

	return []Scene{
		{Name: "clean", Gem: cleanGem, Objects: nil},
		included,
		{Name: "pleochroic", Gem: pleoGem, Objects: nil},
	}
}

func includedObjects(host *Medium) []Object {
	bubble := &Medium{Name: "gas", IOR: 1.0}
	liquid := &Medium{Name: "liquid", IOR: 1.42, Sigma: Vec3{0.05, 0.15, 0.1}}
	crystal := &Medium{Name: "rutile", IOR: 1.9, Sigma: Vec3{0.6, 0.35, 0.15}}

	// A deliberately sparse population: each inclusion must read as a
	// distinct internal feature rather than turning the stone cloudy.
	objs := []Object{
		// One rounded liquid droplet: bends light but stays transparent.
		&Ellipsoid{
			Center: Vec3{-0.2, 0.05, 0.05}, Radius: Vec3{0.14, 0.11, 0.12},
			Spin: 0.6, Interior: liquid,
		},
		// One gas bubble: IOR below the host gives strong local refraction.
		&Ellipsoid{
			Center: Vec3{0.18, 0.1, 0.16}, Radius: Vec3{0.07, 0.07, 0.07},
			Interior: bubble,
		},
		// One slender rutile crystal.
		&Ellipsoid{
			Center: Vec3{0.22, 0.0, -0.12}, Radius: Vec3{0.04, 0.18, 0.04},
			Spin: 0.9, Interior: crystal,
		},
	}

	// One tiny opaque needle for a single glinting internal point.
	needles := []Vec3{{-0.08, -0.15, -0.18}}
	for _, c := range needles {
		objs = append(objs, &Ellipsoid{
			Center: c, Radius: Vec3{0.015, 0.015, 0.015},
			Interior: host, Opaque: true, Tint: Vec3{0.9, 0.85, 0.7},
		})
	}
	return objs
}
