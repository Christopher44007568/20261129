package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"fabricball/internal/render"
	"fabricball/internal/weave"
)

func main() {
	size := flag.Int("size", 512, "square output image size in pixels")
	outDir := flag.String("out", "artifacts", "directory for rendered PNG files")
	yaw := flag.Float64("yaw", 0, "camera yaw in radians")
	pitch := flag.Float64("pitch", 0.08, "camera pitch in radians")
	flag.Parse()

	renderer := render.NewRenderer(*size, *yaw, *pitch)
	for _, material := range weave.Materials() {
		pixels := renderer.Render(material)
		path := filepath.Join(*outDir, material.Name+"_material_ball.png")
		if err := render.EncodePNG(path, *size, *size, pixels); err != nil {
			log.Fatalf("write %s: %v", path, err)
		}
		fmt.Println("rendered", path)
	}
}
