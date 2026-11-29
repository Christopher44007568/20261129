package main

import (
	"math"

	"ferrous/render"
	"ferrous/sim"
)

const groundY = -1.15

// Group describes one weathering stage: one simulation snapshot shared by
// three differently sized spheres with independent texture rotations.
type Group struct {
	Name    string
	Sub     string
	Surface *sim.Surface
	CenterX float64
}

func buildScene(groups []Group) *render.Scene {
	sc := &render.Scene{
		GroundY: groundY,
		Ambient: render.Vec3{X: 0.5, Y: 0.55, Z: 0.65},
		Lights: []render.Light{
			{
				Dir:       render.Vec3{X: -0.45, Y: 0.8, Z: -0.4},
				Color:     render.Vec3{X: 1, Y: 0.96, Z: 0.9},
				Intensity: 2.4,
				Radius:    0.03,
			},
			{
				Dir:       render.Vec3{X: 0.6, Y: 0.35, Z: 0.5},
				Color:     render.Vec3{X: 0.55, Y: 0.65, Z: 0.85},
				Intensity: 0.7,
				Radius:    0.08,
			},
		},
	}

	for gi, g := range groups {
		pl := &render.Platform{
			Center: render.Vec3{X: g.CenterX, Y: 0, Z: 0},
			Radius: 1.85,
			TopY:   groundY + 0.06,
		}
		sc.Platforms = append(sc.Platforms, pl)

		// Three spheres: large rear, small front-center, medium front-right.
		layout := []struct {
			offset render.Vec3
			radius float64
			yaw    float64
		}{
			{render.Vec3{X: -0.55, Y: 0, Z: -0.45}, 0.95, float64(gi) * 0.7},
			{render.Vec3{X: 0.05, Y: 0, Z: 0.55}, 0.58, 1.9 + float64(gi)},
			{render.Vec3{X: 0.75, Y: 0, Z: 0.15}, 0.72, 3.3 + float64(gi)*1.3},
		}
		for _, sp := range layout {
			center := render.Vec3{
				X: g.CenterX + sp.offset.X,
				Y: pl.TopY + sp.radius - 0.02,
				Z: sp.offset.Z,
			}
			sc.Spheres = append(sc.Spheres,
				render.NewSphere(center, sp.radius, sp.yaw, g.Surface))
		}
	}
	return sc
}

func camera(w, h int) render.Camera {
	return render.Camera{
		Origin:  render.Vec3{X: 0, Y: 0.35, Z: 9.4},
		Forward: render.Vec3{X: 0, Y: 0, Z: -1},
		Up:      render.Vec3{X: 0, Y: 1, Z: 0},
		FovY:    34 * math.Pi / 180,
		Width:   w,
		Height:  h,
	}
}
