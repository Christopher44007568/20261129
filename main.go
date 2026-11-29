package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

const (
	imageWidth  = 1600
	imageHeight = 1000
)

type frame struct {
	Pix []color.RGBA
}

func newFrame() *frame {
	return &frame{Pix: make([]color.RGBA, imageWidth*imageHeight)}
}

func (f *frame) set(x, y int, c V3) {
	if x < 0 || x >= imageWidth || y < 0 || y >= imageHeight {
		return
	}
	f.Pix[y*imageWidth+x] = c.ToRGBA()
}

func (f *frame) save(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, imageWidth, imageHeight))
	for i, c := range f.Pix {
		img.Pix[i*4+0] = c.R
		img.Pix[i*4+1] = c.G
		img.Pix[i*4+2] = c.B
		img.Pix[i*4+3] = 255
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(out, img); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

type manifest struct {
	GeneratedAt        string  `json:"generatedAt"`
	Width              int     `json:"width"`
	Height             int     `json:"height"`
	Seed               int64   `json:"seed"`
	Cells              int     `json:"cells"`
	MinCenterDistance  float64 `json:"minCenterDistance"`
	LeadCoverage       float64 `json:"leadCoverage"`
	ProjectionGain     float64 `json:"projectionGain"`
	MaxProjectionRatio float64 `json:"maxProjectionRatio"`
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	seed := flag.Int64("seed", 20261129, "deterministic scene seed")
	flag.Parse()

	start := time.Now()
	scene, err := buildScene(*seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, "build scene:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	outputs := []struct {
		name string
		img  *frame
	}{
		{"front.png", renderFront(scene)},
		{"night.png", renderNight(scene)},
		{"wall.png", renderWall(scene)},
	}
	for _, out := range outputs {
		path := filepath.Join(*outDir, out.name)
		if err := out.img.save(path); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s\n", path)
	}

	stats := scene.stats()
	stats.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
	stats.Seed = *seed
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	path := filepath.Join(*outDir, "render_manifest.json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("rendered in %s\n", time.Since(start).Round(time.Millisecond))
}
