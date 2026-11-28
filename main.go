package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

type viewSpec struct {
	name   string
	pos    Vec3
	target Vec3
	up     Vec3
	fovY   float64
}

func demoViews() []viewSpec {
	return []viewSpec{
		{
			name:   "front",
			pos:    Vec3{0.15, 1.55, 5.25},
			target: Vec3{0, 0.72, 0},
			up:     Vec3{0, 1, 0},
			fovY:   35,
		},
		{
			name:   "grazing",
			pos:    Vec3{4.75, 0.82, 1.05},
			target: Vec3{0, 0.67, 0},
			up:     Vec3{0, 1, 0},
			fovY:   38,
		},
		{
			name:   "top",
			pos:    Vec3{0.35, 6.15, 1.75},
			target: Vec3{0, 0.38, 0},
			up:     Vec3{0, 1, 0},
			fovY:   42,
		},
	}
}

func renderView(spec viewSpec, width, height, ss int, tris []triangle) *image.RGBA {
	aspect := float64(width) / float64(height)
	cam := newCamera(spec.pos, spec.target, spec.up, spec.fovY, 0.025, 50, aspect)
	r := newRenderer(width, height, ss, cam, tris)
	return r.rasterize()
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 128*1024)
	encErr := png.Encode(w, img)
	flushErr := w.Flush()
	closeErr := f.Close()
	if encErr != nil {
		return encErr
	}
	if flushErr != nil {
		return flushErr
	}
	return closeErr
}

func main() {
	width := flag.Int("width", 1200, "output width in pixels")
	height := flag.Int("height", 750, "output height in pixels")
	ss := flag.Int("ss", 3, "supersampling factor per axis")
	outDir := flag.String("out", "renders", "output directory")
	flag.Parse()

	if *width < 32 || *height < 32 || *ss < 1 {
		fmt.Fprintln(os.Stderr, "width and height must be at least 32; ss must be at least 1")
		os.Exit(2)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "create output directory:", err)
		os.Exit(1)
	}

	tris := buildScene()
	fmt.Printf("scene: %d triangles, foliage cards are single surfaces with cutout alpha\n", len(tris))
	for _, spec := range demoViews() {
		start := time.Now()
		img := renderView(spec, *width, *height, *ss, tris)
		path := filepath.Join(*outDir, spec.name+".png")
		if err := writePNG(path, img); err != nil {
			fmt.Fprintln(os.Stderr, "write", path, ":", err)
			os.Exit(1)
		}
		fmt.Printf("%-8s %dx%d ss=%d  %6.2fs  %s\n", spec.name, *width, *height, *ss, time.Since(start).Seconds(), path)
	}
}
