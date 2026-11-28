package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func mat(name string, r, g, b float64) Material {
	return Material{Name: name, Base: Vec3{r, g, b}, Present: true}
}

// demoCatalog builds a sample asset set exhibiting each defect class.
func demoCatalog() []Asset {
	assets := []Asset{
		{ID: "crate", Name: "CRATE", MaxDimMeters: 1.2,
			Mesh: cubeMesh(1.2, mat("wood", 0.62, 0.45, 0.28))},
		{ID: "ball", Name: "BALL", MaxDimMeters: 0.6,
			Mesh: sphereMesh(0.3, 24, 16, mat("paint", 0.25, 0.45, 0.80))},
		{ID: "ring", Name: "RING", MaxDimMeters: 2.0,
			Mesh: torusMesh(0.8, 0.3, 28, 14, mat("steel", 0.70, 0.72, 0.75))},
		{ID: "pylon", Name: "PYLON", MaxDimMeters: 0.75,
			Mesh: coneMesh(0.25, 0.75, 20, mat("rubber", 0.85, 0.40, 0.15))},
	}

	// asset with missing material -> checkerboard, never black
	ghost := sphereMesh(0.5, 24, 16, Material{Name: "", Present: false})
	assets = append(assets, Asset{ID: "ghost", Name: "GHOST", MaxDimMeters: 1.0, Mesh: ghost})

	// asset with flipped normals on part of the sphere
	bad := sphereMesh(0.4, 24, 16, mat("resin", 0.35, 0.75, 0.45))
	for i := range bad.Normals {
		if bad.Verts[i].Y > 0 && bad.Verts[i].X > 0 {
			bad.Normals[i] = bad.Normals[i].Mul(-1)
		}
	}
	assets = append(assets, Asset{ID: "lamp", Name: "LAMP", MaxDimMeters: 0.8, Mesh: bad})

	// asset with out-of-range and degenerate UVs
	uvBad := cubeMesh(0.9, mat("fabric", 0.55, 0.35, 0.65))
	for i := range uvBad.UVs {
		uvBad.UVs[i].X *= 3.5 // out of [0,1]
	}
	uvBad.UVs[2] = uvBad.UVs[1] // collapse a UV triangle
	uvBad.UVs[3] = uvBad.UVs[1]
	assets = append(assets, Asset{ID: "sofa", Name: "SOFA", MaxDimMeters: 0.9, Mesh: uvBad})

	// asset with implausible scale
	tiny := torusMesh(0.6, 0.25, 24, 12, mat("brass", 0.80, 0.65, 0.30))
	assets = append(assets, Asset{ID: "ring2", Name: "RING-02", MaxDimMeters: 0.004, Mesh: tiny})

	return assets
}

func main() {
	out := flag.String("out", "thumbnails.png", "output PNG path")
	cell := flag.Int("cell", 220, "thumbnail cell size in pixels")
	cols := flag.Int("cols", 4, "grid columns")
	flag.Parse()

	assets := demoCatalog()
	n := len(assets)
	if *cols < 1 {
		*cols = 1
	}
	rows := (n + *cols - 1) / *cols

	gap := 8
	w := *cols**cell + (*cols+1)*gap
	h := rows**cell + (rows+1)*gap
	grid := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{0x12, 0x13, 0x16, 0xFF}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			grid.SetRGBA(x, y, bg)
		}
	}

	for i, a := range assets {
		issues := Validate(a)
		thumb := RenderThumbnail(a, *cell)
		Overlay(thumb, a, issues, *cell)

		r := i / *cols
		c := i % *cols
		ox := gap + c*(*cell+gap)
		oy := gap + r*(*cell+gap)
		for y := 0; y < *cell; y++ {
			for x := 0; x < *cell; x++ {
				grid.SetRGBA(ox+x, oy+y, thumb.RGBAAt(x, y))
			}
		}
		fmt.Printf("%-8s %-6s %s\n", a.ID, statusWord(statusOf(issues)), summarize(issues))
	}

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, grid); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%dx%d, %d assets)\n", *out, w, h, n)
}

func statusWord(s Status) string {
	switch s {
	case StatusError:
		return "ERROR"
	case StatusWarning:
		return "WARN"
	}
	return "OK"
}

func summarize(issues []Issue) string {
	if len(issues) == 0 {
		return "no issues"
	}
	s := ""
	for i, is := range issues {
		if i > 0 {
			s += "; "
		}
		s += "[" + is.Code + "] " + is.Message
	}
	return s
}
