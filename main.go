// Command depthcoding renders the same scene three times to compare
// redundant depth encodings: hue, luminance, outline and size.
//
// Outputs (written to ./artifacts):
//   full.png       - all four encodings active
//   color_only.png - only hue + luminance
//   no_color.png   - only outline + size (color channels removed)
//
// Pure Go standard library, no external dependencies.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

// Object is a sphere in the scene. Z is normalized depth: 0 = nearest, 1 = farthest.
type Object struct {
	X, Y float64 // center in [0,1] scene coordinates
	Z    float64 // depth in [0,1]
}

// Encodings toggles each redundant depth channel independently.
type Encodings struct {
	Hue       bool // map depth to hue (near = warm, far = cool)
	Luminance bool // map depth to brightness (near = bright, far = dark)
	Outline   bool // map depth to outline thickness (near = thick)
	Size      bool // map depth to radius (near = large)
}

var (
	encFull      = Encodings{Hue: true, Luminance: true, Outline: true, Size: true}
	encColorOnly = Encodings{Hue: true, Luminance: true}
	encNoColor   = Encodings{Outline: true, Size: true}
)

// scene holds a modest number of well-separated objects so that stacking
// all four encodings stays readable instead of overcrowding the frame.
var scene = []Object{
	{X: 0.16, Y: 0.24, Z: 0.05},
	{X: 0.24, Y: 0.30, Z: 0.55}, // partially occluded by the nearest object
	{X: 0.46, Y: 0.16, Z: 0.30},
	{X: 0.78, Y: 0.22, Z: 0.62},
	{X: 0.30, Y: 0.52, Z: 0.88},
	{X: 0.60, Y: 0.44, Z: 0.14},
	{X: 0.68, Y: 0.50, Z: 0.48}, // occluded by the z=0.14 object
	{X: 0.14, Y: 0.78, Z: 0.55},
	{X: 0.44, Y: 0.74, Z: 0.72},
	{X: 0.72, Y: 0.80, Z: 0.22},
	{X: 0.79, Y: 0.83, Z: 0.70}, // occluded by the z=0.22 object
}

func main() {
	outDir := "artifacts"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	renders := []struct {
		name string
		enc  Encodings
	}{
		{"full", encFull},
		{"color_only", encColorOnly},
		{"no_color", encNoColor},
	}
	for _, r := range renders {
		img := Render(scene, r.enc, 900, 600)
		path := filepath.Join(outDir, r.name+".png")
		if err := savePNG(path, img); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", path)
	}
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
