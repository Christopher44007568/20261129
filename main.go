package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"woodgrain/internal/wood"
)

type manifest struct {
	Seed       uint64          `json:"seed"`
	Size       [2]int          `json:"size"`
	RingWidth  float64         `json:"ringWidth"`
	Projection string          `json:"projection"`
	Continuity string          `json:"continuity"`
	Images     []manifestImage `json:"images"`
}

type manifestImage struct {
	File        string     `json:"file"`
	View        string     `json:"view"`
	Description string     `json:"description"`
	Face        string     `json:"face"`
	Normal      [3]float64 `json:"normal"`
	Offset      float64    `json:"offset"`
}

func main() {
	outDir := flag.String("out", "artifacts", "directory for rendered PNG files")
	width := flag.Int("width", 1200, "image width in pixels")
	height := flag.Int("height", 900, "image height in pixels")
	samples := flag.Int("samples", 2, "supersampling factor per axis")
	seed := flag.Uint64("seed", 20261129, "deterministic wood seed")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	field := wood.NewField(*seed)
	m := manifest{
		Seed:       *seed,
		Size:       [2]int{*width, *height},
		RingWidth:  field.RingWidth,
		Projection: "每条光线在物体空间求交后，直接采样同一个三维密度场",
		Continuity: "相邻切面在共享边线上的世界坐标重合，年轮相位与密度连续",
	}

	for _, view := range wood.DefaultViews() {
		specimen := wood.SpecimenForView(view.Name)
		start := time.Now()
		img := wood.RenderSpecimen(field, specimen, view, wood.RenderOptions{
			Width:       *width,
			Height:      *height,
			Supersample: *samples,
		})
		path := filepath.Join(*outDir, view.Name+".png")
		if err := writePNG(path, img); err != nil {
			fatal(err)
		}
		plane := specimen.PlaneFor(faceForView(view.Name))
		m.Images = append(m.Images, manifestImage{
			File:        filepath.Base(path),
			View:        view.Name,
			Description: view.Description,
			Face:        plane.Face.String(),
			Normal:      [3]float64{plane.Normal.X, plane.Normal.Y, plane.Normal.Z},
			Offset:      plane.Offset,
		})
		fmt.Printf("%-12s %4dx%-4d  %s\n", view.Name, *width, *height, time.Since(start).Round(time.Millisecond))
	}
	if err := writeManifest(filepath.Join(*outDir, "render-manifest.json"), m); err != nil {
		fatal(err)
	}
}

func faceForView(name string) wood.Face {
	switch name {
	case "transverse":
		return wood.FaceTransverse
	case "tangential":
		return wood.FaceRight
	default:
		return wood.FaceOblique
	}
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	return encoder.Encode(file, img)
}

func writeManifest(path string, m manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "woodgrain:", err)
	os.Exit(1)
}
