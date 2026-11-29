package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"hatchlab"
)

func deg(v float64) float64 { return v * math.Pi / 180 }

func main() {
	width := flag.Int("width", 1100, "output width per panel")
	height := flag.Int("height", 880, "output height per panel")
	samples := flag.Int("samples", 3, "linear supersamples per axis")
	outDir := flag.String("out", "artifacts", "output directory")
	only := flag.String("only", "", "render one scene: sphere, cloth, or plate")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	opts := hatchlab.RenderOptions{Width: *width, Height: *height, Samples: *samples}
	scenes := map[string]hatchlab.Scene{
		"sphere": &hatchlab.Sphere{
			Center: hatchlab.V(0, 0, 0),
			Radius: 1,
			Cam: hatchlab.Camera{
				Eye:    hatchlab.V(0.10, 0.20, 2.72),
				Target: hatchlab.V(-0.02, 0, 0),
				Up:     hatchlab.V(0, 1, 0),
				FovY:   deg(37),
			},
		},
		"cloth": &hatchlab.Cloth{
			Cam: hatchlab.Camera{
				Eye:    hatchlab.V(0.24, 1.72, 1.95),
				Target: hatchlab.V(-0.04, 0, 0.02),
				Up:     hatchlab.V(0, 1, 0),
				FovY:   deg(42),
			},
		},
		"plate": &hatchlab.Plate{
			Angle: deg(25),
			Tilt:  deg(8),
			Cam: hatchlab.Camera{
				Eye:    hatchlab.V(0.04, 0.12, 3.15),
				Target: hatchlab.V(0, 0, 0),
				Up:     hatchlab.V(0, 1, 0),
				FovY:   deg(37),
			},
		},
	}

	order := []string{"sphere", "cloth", "plate"}
	rendered := make(map[string]image.Image, len(order))
	for _, name := range order {
		if *only != "" && *only != name {
			continue
		}
		start := time.Now()
		img := hatchlab.Render(scenes[name], opts)
		path := filepath.Join(*outDir, name+".png")
		if err := writePNG(path, img); err != nil {
			log.Fatal(err)
		}
		rendered[name] = img
		fmt.Printf("%-6s %s (%s)\n", name, path, time.Since(start).Round(time.Millisecond))
	}
	if len(rendered) == len(order) {
		path := filepath.Join(*outDir, "gallery.png")
		if err := writePNG(path, buildGallery(rendered)); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("gallery %s\n", path)
		path = filepath.Join(*outDir, "motion.png")
		if err := writePNG(path, renderMotionStrip(*samples)); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("motion  %s\n", path)
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
