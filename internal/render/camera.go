package render

import (
	"math"

	"vcolorcheck/internal/mesh"
)

// Camera is a simple look-at perspective camera. The mesh is recentered
// and uniformly scaled to fit the unit sphere, so any input coordinate
// scale produces a comparable preview.
type Camera struct {
	center [3]float64
	scale  float64
	eye    [3]float64
	focal  float64
}

const cameraDistance = 2.6

// NewCamera frames the mesh bounding sphere in front of the camera.
func NewCamera(m *mesh.Mesh) Camera {
	minP, maxP := m.Bounds()
	var c [3]float64
	radius := 0.0
	for i := 0; i < 3; i++ {
		c[i] = (minP[i] + maxP[i]) / 2
		ext := (maxP[i] - minP[i]) / 2
		if ext > radius {
			radius = ext
		}
	}
	if radius <= 0 || math.IsNaN(radius) {
		radius = 1
	}
	return Camera{
		center: c,
		scale:  1 / radius,
		eye:    [3]float64{0, 0, cameraDistance},
		focal:  1.5,
	}
}

// project transforms a world position into normalized view coordinates
// (x, y in roughly [-1,1], z is the positive view-space depth).
func (cam Camera) project(p [3]float64) (x, y, z float64) {
	fx := (p[0] - cam.center[0]) * cam.scale
	fy := (p[1] - cam.center[1]) * cam.scale
	fz := (p[2] - cam.center[2]) * cam.scale
	// View direction is -Z; eye at +Z looking toward origin.
	depth := cameraDistance - fz
	if depth <= 1e-6 {
		depth = 1e-6
	}
	s := cam.focal / depth
	return fx * s, fy * s, depth
}

// VertexNormals averages incident face normals per vertex.
func VertexNormals(m *mesh.Mesh) [][3]float64 {
	normals := make([][3]float64, len(m.Vertices))
	for _, f := range m.Faces {
		a := m.Vertices[f[0]]
		b := m.Vertices[f[1]]
		c := m.Vertices[f[2]]
		u := sub3(pos(b), pos(a))
		v := sub3(pos(c), pos(a))
		n := cross3(u, v)
		for _, idx := range f {
			normals[idx] = add3(normals[idx], n)
		}
	}
	for i, n := range normals {
		normals[i] = normalize3(n)
	}
	return normals
}

func pos(v mesh.Vertex) [3]float64 { return [3]float64{v.X, v.Y, v.Z} }

func sub3(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func add3(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func cross3(a, b [3]float64) [3]float64 {
	return [3]float64{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

func normalize3(v [3]float64) [3]float64 {
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if l < 1e-12 {
		return [3]float64{0, 0, 1}
	}
	return [3]float64{v[0] / l, v[1] / l, v[2] / l}
}
