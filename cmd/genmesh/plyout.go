package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func nanToken() float64 { return math.NaN() }
func infToken() float64 { return math.Inf(1) }

// writePLY serializes the grid. nx is fixed at 6 to match gridMesh.
func writePLY(path string, verts []vtx, colorspace string, hasAlpha bool, _ bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	nx := 6
	fmt.Fprintln(w, "ply")
	fmt.Fprintln(w, "format ascii 1.0")
	if colorspace != "" {
		fmt.Fprintf(w, "comment colorspace %s\n", colorspace)
	}
	fmt.Fprintf(w, "element vertex %d\n", len(verts))
	fmt.Fprintln(w, "property float x")
	fmt.Fprintln(w, "property float y")
	fmt.Fprintln(w, "property float z")
	fmt.Fprintln(w, "property float red")
	fmt.Fprintln(w, "property float green")
	fmt.Fprintln(w, "property float blue")
	if hasAlpha {
		fmt.Fprintln(w, "property float alpha")
	}

	faces := make([][3]int, 0, (nx-1)*(nx-1)*2)
	for j := 0; j+1 < nx; j++ {
		for i := 0; i+1 < nx; i++ {
			a := j*nx + i
			b := a + 1
			d := (j+1)*nx + i
			c := d + 1
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	fmt.Fprintf(w, "element face %d\n", len(faces))
	fmt.Fprintln(w, "property list uchar int vertex_indices")
	fmt.Fprintln(w, "end_header")

	for _, v := range verts {
		fmt.Fprintf(w, "%g %g %g %s %s %s",
			v.x, v.y, v.z, num(v.r), num(v.g), num(v.b))
		if hasAlpha {
			fmt.Fprintf(w, " %s", num(v.a))
		}
		fmt.Fprintln(w)
	}
	for _, fc := range faces {
		fmt.Fprintf(w, "3 %d %d %d\n", fc[0], fc[1], fc[2])
	}
	return w.Flush()
}

// num formats floats, spelling NaN/Inf with PLY-friendly tokens.
func num(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	default:
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
}
