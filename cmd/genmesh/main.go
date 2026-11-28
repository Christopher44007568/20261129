// genmesh emits small demo PLY meshes that exercise every check:
// clean sRGB, clean linear, and a broken mesh with out-of-range
// channels, bad alpha and a missing/mislabeled color-space header.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type vtx struct {
	x, y, z float64
	r, g, b float64
	a       float64
}

func main() {
	out := "testdata"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fail(err)
	}

	clean := gridMesh(6, 6)
	writePLY(filepath.Join(out, "clean_srgb.ply"), clean, "sRGB", true, true)
	writePLY(filepath.Join(out, "clean_linear.ply"), toLinear(clean), "Linear", true, true)
	writePLY(filepath.Join(out, "broken_missing.ply"), broken(clean), "", true, true)
	writePLY(filepath.Join(out, "broken_mislabel.ply"), broken(clean), "Linear", true, true)
	fmt.Println("generated demo meshes in", out)
}

// gridMesh builds a flat x/y grid in the z=0 plane with two triangles
// per cell and smooth pastel vertex colors plus a few transparent rows.
func gridMesh(nx, ny int) []vtx {
	verts := make([]vtx, nx*ny)
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			u := float64(i) / float64(nx-1)
			v := float64(j) / float64(ny-1)
			idx := j*nx + i
			verts[idx] = vtx{
				x: u - 0.5, y: v - 0.5, z: 0,
				r: 0.15 + 0.7*u,
				g: 0.2 + 0.6*v,
				b: 0.9 - 0.4*u,
				a: 1,
			}
			if i == 0 {
				verts[idx].a = 0.35 // valid transparent edge
			}
		}
	}
	return verts
}

func toLinear(in []vtx) []vtx {
	out := make([]vtx, len(in))
	for i, v := range in {
		v.r = srgbToLinear(v.r)
		v.g = srgbToLinear(v.g)
		v.b = srgbToLinear(v.b)
		out[i] = v
	}
	return out
}

// broken injects every anomaly class into known vertex indices:
//
//	0  -> R above range        (range)
//	1  -> G negative           (range)
//	7  -> B NaN                (range)
//	13 -> alpha negative       (alpha)
//	20 -> alpha > 1            (alpha)
//	31 -> +Inf color           (range)
func broken(in []vtx) []vtx {
	out := make([]vtx, len(in))
	copy(out, in)
	out[0].r = 1.6
	out[1].g = -0.4
	out[7].b = nanToken()
	out[13].a = -0.8
	out[20].a = 1.25
	out[31].r = infToken()
	return out
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "genmesh:", err)
	os.Exit(1)
}
