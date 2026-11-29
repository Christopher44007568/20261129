package main

import "math"

// Ring is one horizontal vertex loop of the cut, at height Y with radius R.
type Ring struct {
	Y, R float64
}

// BrilliantCut builds a convex faceted polyhedron (round brilliant style)
// as a list of half-space planes. Every facet contributes one tangent plane.
func BrilliantCut(interior *Medium) *Polyhedron {
	const k = 8 // girdle facets
	rings := []Ring{
		{Y: 0.36, R: 0.45}, // table
		{Y: 0.24, R: 1.0},  // crown outer edge
		{Y: -0.04, R: 1.0}, // girdle
		{Y: -0.42, R: 0.62},
		{Y: -0.72, R: 0.12}, // near-culet
	}

	var verts [][]Vec3
	for _, rg := range rings {
		loop := make([]Vec3, k)
		for i := 0; i < k; i++ {
			a := 2 * math.Pi * float64(i) / k
			loop[i] = Vec3{rg.R * math.Cos(a), rg.Y, rg.R * math.Sin(a)}
		}
		verts = append(verts, loop)
	}

	var planes []Plane
	add := func(a, b, c Vec3) {
		n := b.Sub(a).Cross(c.Sub(a)).Norm()
		if n.Dot(a) < 0 {
			n = n.Scale(-1)
		}
		planes = append(planes, Plane{Normal: n, Offset: n.Dot(a)})
	}

	// Top table and bottom culet point.
	tableCenter := Vec3{0, rings[0].Y, 0}
	culet := Vec3{0, rings[len(rings)-1].Y, 0}

	for i := 0; i < k; i++ {
		j := (i + 1) % k
		// Flat table facet on top.
		add(tableCenter, verts[0][i], verts[0][j])
		// Frustum facets between every adjacent ring pair.
		for r := 0; r < len(rings)-1; r++ {
			a0, a1 := verts[r][i], verts[r][j]
			b0, b1 := verts[r+1][i], verts[r+1][j]
			add(a0, a1, b1)
			add(a0, b1, b0)
		}
		// Closing pavilion triangle from the smallest ring to the culet.
		last := len(rings) - 1
		add(culet, verts[last][i], verts[last][j])
	}

	// Merge nearly identical planes to keep the convex hull lean.
	return &Polyhedron{Planes: dedupe(planes), Interior: interior}
}

func dedupe(in []Plane) []Plane {
	var out []Plane
	for _, p := range in {
		dup := false
		for _, q := range out {
			if math.Abs(p.Normal.Dot(q.Normal)) > 0.9999 &&
				math.Abs(p.Offset-q.Offset) < 1e-4 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, p)
		}
	}
	return out
}
