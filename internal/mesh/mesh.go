// Package mesh holds the in-memory vertex-color mesh and the PLY loader.
package mesh

import "vcolorcheck/internal/colorspace"

// Mesh is a triangle mesh with optional per-vertex RGBA colors.
// Color channels are stored in their raw, declared encoding and are NOT
// normalized beyond the PLY type conversion (uchar -> /255). Invalid or
// out-of-range values are intentionally preserved until the check stage.
type Mesh struct {
	Name       string
	Vertices   []Vertex
	Faces      [][3]int
	HasAlpha   bool
	ColorSpace colorspace.Space
	// Declared is the raw header token, e.g. "sRGB", "linear", "".
	Declared string
}

// Vertex stores position and raw color. NaN/Inf may appear in color.
type Vertex struct {
	X, Y, Z float64
	R, G, B float64
	A       float64
}

// RGBA returns the four raw channels, alpha defaulting to 1 when absent.
func (v Vertex) RGBA(hasAlpha bool) (r, g, b, a float64) {
	a = 1
	if hasAlpha {
		a = v.A
	}
	return v.R, v.G, v.B, a
}

// Bounds returns the axis-aligned bounding box of vertex positions.
func (m *Mesh) Bounds() (minP, maxP [3]float64) {
	if len(m.Vertices) == 0 {
		return
	}
	minP = [3]float64{m.Vertices[0].X, m.Vertices[0].Y, m.Vertices[0].Z}
	maxP = minP
	for _, v := range m.Vertices {
		p := [3]float64{v.X, v.Y, v.Z}
		for i := 0; i < 3; i++ {
			if p[i] < minP[i] {
				minP[i] = p[i]
			}
			if p[i] > maxP[i] {
				maxP[i] = p[i]
			}
		}
	}
	return
}
