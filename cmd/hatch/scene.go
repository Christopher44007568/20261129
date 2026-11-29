package main

import "math"

// tangent modes for box faces.
const (
	tanAuto     = iota // wall: vertical; top/bottom: local X
	tanVertical        // force world-up-ish direction
	tanAlongX          // rails, fence boards
)

type Scene struct {
	Prims []Primitive
	Light Vec3
}

func rotY(v Vec3, yaw float64) Vec3 {
	c, s := math.Cos(yaw), math.Sin(yaw)
	return Vec3{c*v.X + s*v.Z, v.Y, -s*v.X + c*v.Z}
}

func addTri(out *[]Tri, a, b, c, n, tan Vec3, face int) {
	*out = append(*out, Tri{V0: a, V1: b, V2: c, Normal: n, Tangent: tan, FaceID: face})
}

// makeBox builds an axis-aligned box in local space, then rotates around Y.
func makeBox(center Vec3, sx, sy, sz, yaw float64, mat Material, id, tanMode int) *Mesh {
	hx, hy, hz := sx/2, sy/2, sz/2
	v := []Vec3{
		{-hx, -hy, -hz}, {hx, -hy, -hz}, {hx, hy, -hz}, {-hx, hy, -hz},
		{-hx, -hy, hz}, {hx, -hy, hz}, {hx, hy, hz}, {-hx, hy, hz},
	}
	for i := range v {
		v[i] = rotY(v[i], yaw).Add(center)
	}
	faces := []struct {
		idx                 [3]int
		n                   Vec3
		face                int
		tanLocal            Vec3
		forceVertical, useX bool
	}{
		{[3]int{0, 3, 2}, Vec3{0, 0, -1}, 0, Vec3{1, 0, 0}, false, false},
		{[3]int{0, 2, 1}, Vec3{0, 0, -1}, 0, Vec3{1, 0, 0}, false, false},
		{[3]int{4, 5, 6}, Vec3{0, 0, 1}, 1, Vec3{1, 0, 0}, false, false},
		{[3]int{4, 6, 7}, Vec3{0, 0, 1}, 1, Vec3{1, 0, 0}, false, false},
		{[3]int{0, 1, 5}, Vec3{0, -1, 0}, 2, Vec3{1, 0, 0}, false, true},
		{[3]int{0, 5, 4}, Vec3{0, -1, 0}, 2, Vec3{1, 0, 0}, false, true},
		{[3]int{3, 7, 6}, Vec3{0, 1, 0}, 3, Vec3{1, 0, 0}, false, true},
		{[3]int{3, 6, 2}, Vec3{0, 1, 0}, 3, Vec3{1, 0, 0}, false, true},
		{[3]int{0, 4, 7}, Vec3{-1, 0, 0}, 4, Vec3{0, 1, 0}, true, false},
		{[3]int{0, 7, 3}, Vec3{-1, 0, 0}, 4, Vec3{0, 1, 0}, true, false},
		{[3]int{1, 2, 6}, Vec3{1, 0, 0}, 5, Vec3{0, 1, 0}, true, false},
		{[3]int{1, 6, 5}, Vec3{1, 0, 0}, 5, Vec3{0, 1, 0}, true, false},
	}
	var tris []Tri
	for _, f := range faces {
		n := rotY(f.n, yaw)
		tan := f.tanLocal
		switch {
		case tanMode == tanVertical:
			tan = Vec3{0, 1, 0}
		case tanMode == tanAlongX:
			tan = rotY(Vec3{1, 0, 0}, yaw)
		case f.useX:
			tan = rotY(Vec3{1, 0, 0}, yaw)
		default:
			tan = Vec3{0, 1, 0}
		}
		_ = f.forceVertical
		addTri(&tris, v[f.idx[0]], v[f.idx[1]], v[f.idx[2]], n, tan, f.face)
	}
	for i := range tris {
		fixWinding(&tris[i])
	}
	return &Mesh{Tris: tris, Box: boundsOf(v), ID: id, Mat: mat}
}

// makeRoof builds just the two sloped planes of a gable roof: eave at the
// origin's local Y=0, ridge at height h. It intentionally has no vertical
// faces (the wall box provides those), avoiding coplanar overlaps.
func makeRoof(center Vec3, sx, sz, h, yaw float64, mat Material, id int) *Mesh {
	hx, hz := sx/2, sz/2
	lv := []Vec3{
		{-hx, 0, -hz}, {hx, 0, -hz}, {hx, 0, hz}, {-hx, 0, hz},
		{0, h, -hz}, {0, h, hz},
	}
	v := make([]Vec3, len(lv))
	for i := range lv {
		v[i] = rotY(lv[i], yaw).Add(center)
	}
	var tris []Tri
	ridge := rotY(Vec3{0, 0, 1}, yaw)
	// Explicit outward slope normals: left points -X+up, right points +X+up.
	slope := h / hx
	nLeft := rotY(Vec3{-slope, 1, 0}.Normalize(), yaw)
	nRight := rotY(Vec3{slope, 1, 0}.Normalize(), yaw)
	// Vertices: 0=eave left front, 1=eave right front, 2=eave right back,
	// 3=eave left back, 4=ridge front, 5=ridge back.
	// Left slope and right slope, each split into two triangles.
	addTri(&tris, v[0], v[3], v[5], nLeft, ridge, 0)
	addTri(&tris, v[0], v[5], v[4], nLeft, ridge, 0)
	addTri(&tris, v[1], v[4], v[5], nRight, ridge, 1)
	addTri(&tris, v[1], v[5], v[2], nRight, ridge, 1)
	// Gable end triangles close the prism above the rectangular wall top.
	// They sit above the wall box, so they never share a plane with it.
	nFront := rotY(Vec3{0, 0, -1}, yaw)
	nBack := rotY(Vec3{0, 0, 1}, yaw)
	tris = append(tris, Tri{V0: v[0], V1: v[4], V2: v[1], Normal: nFront, Tangent: Vec3{0, 1, 0}, FaceID: 2, Gable: true})
	tris = append(tris, Tri{V0: v[3], V1: v[2], V2: v[5], Normal: nBack, Tangent: Vec3{0, 1, 0}, FaceID: 2, Gable: true})
	for i := range tris {
		fixWinding(&tris[i])
	}
	return &Mesh{Tris: tris, Box: boundsOf(v), ID: id, Mat: mat}
}

func boundsOf(v []Vec3) AABB {
	b := AABB{Min: v[0], Max: v[0]}
	for _, p := range v[1:] {
		if p.X < b.Min.X {
			b.Min.X = p.X
		}
		if p.Y < b.Min.Y {
			b.Min.Y = p.Y
		}
		if p.Z < b.Min.Z {
			b.Min.Z = p.Z
		}
		if p.X > b.Max.X {
			b.Max.X = p.X
		}
		if p.Y > b.Max.Y {
			b.Max.Y = p.Y
		}
		if p.Z > b.Max.Z {
			b.Max.Z = p.Z
		}
	}
	b.Min = b.Min.Add(Vec3{-1e-4, -1e-4, -1e-4})
	b.Max = b.Max.Add(Vec3{1e-4, 1e-4, 1e-4})
	return b
}

func buildScene() *Scene {
	var prims []Primitive
	id := 0
	nextID := func() int { id++; return id }

	prims = append(prims, &Plane{Y: 0, Mat: MatGrass})

	// Main house: plastered box body (up to the eave) with a tiled gable
	// roof. The wedge's gable triangles sit exactly on the box's front and
	// back planes without interpenetration, so face IDs stay stable.
	houseYaw := 0.6
	// The wall box fills the full rectangular body; the wedge only adds the
	// two sloped roof planes above the eave, so no coplanar faces overlap.
	prims = append(prims, makeBox(Vec3{-1.8, 0.7, 0.6}, 2.2, 1.4, 1.8, houseYaw, MatWall, nextID(), tanAuto))
	prims = append(prims, makeRoof(Vec3{-1.8, 1.4, 0.6}, 2.5, 2.1, 0.95, houseYaw, MatRoof, nextID()))
	prims = append(prims, makeBox(Vec3{-1.8, 0.62, 1.52}, 0.6, 1.24, 0.08, houseYaw, MatDoor, nextID(), tanVertical))

	// Small shed with its own roof orientation.
	shedYaw := -0.8
	prims = append(prims, makeBox(Vec3{2.7, 0.5, 1.7}, 1.4, 1.0, 1.2, shedYaw, MatWall, nextID(), tanAuto))
	prims = append(prims, makeRoof(Vec3{2.7, 1.0, 1.7}, 1.7, 1.5, 0.7, shedYaw, MatRoof, nextID()))

	// Tree: trunk plus two overlapping foliage blobs (curved normals).
	prims = append(prims, makeBox(Vec3{2.2, 0.7, -1.5}, 0.28, 1.4, 0.28, 0, MatTrunk, nextID(), tanVertical))
	prims = append(prims, &Sphere{Center: Vec3{2.2, 1.9, -1.5}, Radius: 0.95, ID: nextID(), Mat: MatFoliage})
	prims = append(prims, &Sphere{Center: Vec3{2.55, 1.55, -1.25}, Radius: 0.7, ID: nextID(), Mat: MatFoliage})

	// Fence running across the scene: horizontal rails and vertical posts.
	for i := 0; i < 5; i++ {
		x := -3.4 + float64(i)*1.1
		prims = append(prims, makeBox(Vec3{x, 0.5, -2.6}, 0.12, 1.0, 0.12, 0, MatFence, nextID(), tanVertical))
	}
	prims = append(prims, makeBox(Vec3{-1.2, 0.75, -2.6}, 4.6, 0.1, 0.08, 0, MatFence, nextID(), tanAlongX))
	prims = append(prims, makeBox(Vec3{-1.2, 0.4, -2.6}, 4.6, 0.1, 0.08, 0, MatFence, nextID(), tanAlongX))

	return &Scene{Prims: prims, Light: Vec3{-0.45, 0.8, 0.5}.Normalize()}
}

type CameraSpec struct {
	Name   string
	Camera Camera
}

func buildCameras() []CameraSpec {
	target := Vec3{0.2, 0.9, 0}
	eye := []Vec3{
		{0.2, 3.0, 7.5},
		{6.8, 3.4, 3.0},
		{-6.2, 2.8, -4.6},
	}
	names := []string{"scene1_front", "scene2_right", "scene3_back"}
	out := make([]CameraSpec, 3)
	for i := range eye {
		out[i] = CameraSpec{Name: names[i], Camera: NewCamera(eye[i], target, 1.25)}
	}
	return out
}
