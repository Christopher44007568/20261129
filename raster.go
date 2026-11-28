package main

import (
	"image"
	"math"
)

// rasterTri draws one z-buffered triangle with barycentric interpolation
// of normals and UVs.
func rasterTri(img *image.RGBA, zbuf []float64, size int,
	x0, y0, z0, x1, y1, z1, x2, y2, z2 float64,
	m Mesh, f [3]int) {

	minX := int(math.Floor(math.Min(x0, math.Min(x1, x2))))
	maxX := int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY := int(math.Floor(math.Min(y0, math.Min(y1, y2))))
	maxY := int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= size {
		maxX = size - 1
	}
	if maxY >= size {
		maxY = size - 1
	}

	d := (y1-y2)*(x0-x2) + (x2-x1)*(y0-y2)
	if math.Abs(d) < 1e-12 {
		return
	}

	hasN := len(m.Normals) == len(m.Verts)
	hasUV := len(m.UVs) == len(m.Verts)
	n0, n1, n2 := Vec3{0, 0, 1}, Vec3{0, 0, 1}, Vec3{0, 0, 1}
	if hasN {
		n0, n1, n2 = m.Normals[f[0]], m.Normals[f[1]], m.Normals[f[2]]
	}

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			w0 := ((y1-y2)*(px-x2) + (x2-x1)*(py-y2)) / d
			w1 := ((y2-y0)*(px-x2) + (x0-x2)*(py-y2)) / d
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			z := w0*z0 + w1*z1 + w2*z2
			i := y*size + x
			if z >= zbuf[i] {
				continue
			}
			zbuf[i] = z

			n := n0.Mul(w0).Add(n1.Mul(w1)).Add(n2.Mul(w2)).Norm()
			// camera looks along +fwd; flip test in view space is implicit
			// via lighting only, so inverted normals show up dark.
			var base Vec3
			if m.Mat.Present {
				base = m.Mat.Base
			} else if hasUV {
				u := m.UVs[f[0]].X*w0 + m.UVs[f[1]].X*w1 + m.UVs[f[2]].X*w2
				v := m.UVs[f[0]].Y*w0 + m.UVs[f[1]].Y*w1 + m.UVs[f[2]].Y*w2
				base = checkerColor(u, v)
			} else {
				base = checkerColor(float64(x)/float64(size), float64(y)/float64(size))
			}
			img.SetRGBA(x, y, toRGB(shade(base, n)))
		}
	}
}
