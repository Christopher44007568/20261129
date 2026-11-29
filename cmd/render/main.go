package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"time"

	"ferrous/render"
	"ferrous/sim"
)

const (
	imgW = 1600
	imgH = 900
)

var stageSteps = map[string]int{
	"NEW METAL":   20,
	"HALF-RUSTED": 95,
	"OLD RUST":    230,
}

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 255} }

func main() {
	out := flag.String("out", "artifacts/ferrous-weathering.png", "output PNG path")
	seed := flag.Uint64("seed", 20261129, "simulation seed")
	flag.Parse()

	start := time.Now()
	surface := sim.NewSurface(*seed)
	groups := []Group{
		{Name: "01   NEW METAL", Sub: "INTACT STEEL / MICRO-SCRATCHES", CenterX: -3.9},
		{Name: "02   HALF-RUSTED", Sub: "GRAVITY-LED OXIDE / HUMIDITY", CenterX: 0},
		{Name: "03   OLD RUST", Sub: "FLAKING CRUST / PITTED BASE", CenterX: 3.9},
	}

	maxStep := 0
	for _, st := range stageSteps {
		if st > maxStep {
			maxStep = st
		}
	}
	for step := 1; step <= maxStep; step++ {
		surface.Step()
		for gi := range groups {
			if stageSteps[stageName(groups[gi].Name)] == step {
				groups[gi].Surface = surface.Clone()
			}
		}
	}
	log.Printf("simulation complete in %v", time.Since(start))

	scene := buildScene(groups)
	renderer := &render.Renderer{
		Scene:   scene,
		Cam:     camera(imgW, imgH),
		Bounces: 1,
	}
	renderStart := time.Now()
	img := renderer.Render(*seed)
	overlay(img, groups)
	log.Printf("render complete in %v", time.Since(renderStart))

	if err := os.MkdirAll(dirOf(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s (%dx%d)", *out, imgW, imgH)
}

// stageName strips the numeric prefix used for display ordering.
func stageName(display string) string {
	for _, name := range []string{"NEW METAL", "HALF-RUSTED", "OLD RUST"} {
		if contains(display, name) {
			return name
		}
	}
	return display
}

func contains(s, sub string) bool {
	if len(sub) > len(s) {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[:i]
		}
	}
	return "."
}

// overlay draws titles, dividers and footer annotations.
func overlay(img *image.RGBA, groups []Group) {
	drawText(img, 60, 48, 4, "FERROUS WEATHERING STUDY", 225, 228, 235)
	drawText(img, 60, 92, 2, "03 MATERIAL STATES / PROCEDURAL GO RENDER", 150, 156, 168)
	drawText(img, 1230, 56, 2, "GO 1.23 / CPU RAY TRACE", 150, 156, 168)

	divider(img, 60, 124, imgW-120)
	for gi, g := range groups {
		// Group centers at -3.9 / 0 / +3.9 world units map to image thirds.
		labelX := 145 + gi*510
		drawText(img, labelX, 200, 3, g.Name, 220, 224, 232)
		drawText(img, labelX, 238, 1, g.Sub, 140, 146, 158)
	}

	divider(img, 60, 818, imgW-120)
	drawText(img, 60, 842, 1, "SEEDS FORM ON SCRATCHES  PITS + SEALED-EDGE SHOULDERS", 150, 156, 168)
	drawText(img, 60, 862, 1, "HUMIDITY CONTROLS ADVECTION + PATCH FLAKING", 150, 156, 168)
	drawText(img, 1080, 852, 1, "EXPOSED FLAKES: CARBON STEEL / OXIDE RIM", 150, 156, 168)
}

func divider(img *image.RGBA, x, y, w int) {
	for i := 0; i < w; i++ {
		img.Set(x+i, y, rgb(90, 96, 108))
	}
}
