package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	outDir := "out"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	const (
		panoW, panoH = 1024, 512
		faceN        = 256
	)

	fmt.Println("generating panorama...")
	pano := genPanorama(panoW, panoH)
	must(savePNG(pano, filepath.Join(outDir, "panorama.png")))

	fmt.Println("building cubemap...")
	cube := BuildCubemap(pano, faceN)

	fmt.Println("rendering cross layout...")
	must(savePNG(RenderCross(cube), filepath.Join(outDir, "cross.png")))

	fmt.Println("rendering six-face strip...")
	must(savePNG(RenderStrip(cube), filepath.Join(outDir, "strip.png")))

	// Re-render views from the cubemap while rotating the camera.
	// Seamless edge filtering keeps these frames free of seam flicker.
	frames := []struct{ yaw, pitch, roll float64 }{
		{0, 0, 0},
		{37, 18, 0},
		{103, -12, 8},
	}
	for _, fr := range frames {
		name := fmt.Sprintf("view_yaw%03.0f_pitch%03.0f.png", fr.yaw, fr.pitch)
		fmt.Println("rendering", name)
		view := RenderView(cube, panoW, panoH, fr.yaw, fr.pitch, fr.roll)
		must(savePNG(view, filepath.Join(outDir, name)))
	}

	fmt.Println("done ->", outDir)
}

func must(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
