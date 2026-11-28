package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", 1000, "full render width")
	height := flag.Int("height", 1200, "full render height")
	zoomSize := flag.Int("zoom", 900, "specular detail render size")
	ss := flag.Int("ss", 2, "supersampling factor per axis")
	flag.Parse()

	if *width < 160 || *height < 160 || *zoomSize < 120 {
		fmt.Fprintln(os.Stderr, "render dimensions are too small")
		os.Exit(2)
	}
	if *ss < 1 || *ss > 4 {
		fmt.Fprintln(os.Stderr, "-ss must be between 1 and 4")
		os.Exit(2)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	start := time.Now()
	profile := NewProfile()
	cracks := NewCrackNetwork(profile, 20261129)
	scene := NewScene(cracks)
	shader := NewShader(scene)
	fullView := FullView(*width, *height, *ss, profile)

	fmt.Printf("rendering %dx%d at %dx supersampling (%d crack seeds)\n",
		*width, *height, *ss, len(cracks.Seeds))
	full := RenderFrame(shader, fullView, false)
	if err := writeColorPNG(filepath.Join(*outDir, "vase_full.png"), full); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := writeMaskPNG(filepath.Join(*outDir, "crack_mask.png"), full); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	target := FindZoomTarget(full, fullView)
	zoomView := ZoomView(full, fullView, target, *zoomSize, *ss)
	zoom := RenderFrame(shader, zoomView, false)
	if err := writeColorPNG(filepath.Join(*outDir, "specular_zoom.png"), zoom); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	specZoom := RenderFrame(shader, zoomView, true)
	if err := writeSpecularPNG(filepath.Join(*outDir, "specular_zoom_isolated.png"), specZoom); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	minW, maxW, meanW := cracks.WidthStats()
	fmt.Printf("zoom at full pixel (%d,%d), magnification %.2fx\n",
		target.PixelX, target.PixelY, zoomView.Scale/fullView.Scale)
	fmt.Printf("crack width (world): %.4f..%.4f, mean %.4f\n", minW, maxW, meanW)
	fmt.Printf("wrote 4 images to %s in %s\n", *outDir, time.Since(start).Round(time.Millisecond))
}
