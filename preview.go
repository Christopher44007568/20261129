//go:build preview

package main

import (
	"image/png"
	"log"
	"os"
	"strconv"
)

func main() {
	idx := 0
	scenes := buildScenes()
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "clean":
			idx = 0
		case "included":
			idx = 1
		case "pleo":
			idx = 2
		}
	}
	yaw := 0.35
	if len(os.Args) > 2 {
		if v, err := strconv.ParseFloat(os.Args[2], 64); err == nil {
			yaw = v
		}
	}
	img := Render(scenes[idx], RenderConfig{
		Width: 360, Height: 360, Samples: 4,
		Yaw: yaw, Pitch: 0.28, Dist: 4.4, FOV: 30,
	})
	f, err := os.Create("/tmp/preview.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
