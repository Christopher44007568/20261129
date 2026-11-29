//go:build !preview

package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	panelW    = 384
	panelH    = 420
	aaSamples = 4
	gifSize   = 210
	gifFrames = 26
)

func main() {
	start := time.Now()
	scenes := buildScenes()

	// Triptych PNG: clean, included, pleochroic side by side.
	triptych := image.NewRGBA(image.Rect(0, 0, panelW*3, panelH))
	for i, scene := range scenes {
		log.Printf("rendering %s gem ...", scene.Name)
		frame := Render(scene, RenderConfig{
			Width: panelW, Height: panelH, Samples: aaSamples,
			Yaw: 0.35, Pitch: 0.28, Dist: 4.4, FOV: 30,
		})
		draw.Draw(triptych,
			image.Rect(i*panelW, 0, (i+1)*panelW, panelH),
			frame, image.Point{}, draw.Src)
	}
	writePNG(filepath.Join("artifacts", "gems.png"), triptych)

	// Parallax GIF: orbit the included gem; fixed inclusions shift
	// relative to the facets as the viewpoint moves.
	included := scenes[1]
	anim := gif.GIF{LoopCount: 0}
	for f := 0; f < gifFrames; f++ {
		yaw := 2 * float64(f) / gifFrames * 3.141592653589793
		frame := Render(included, RenderConfig{
			Width: gifSize, Height: gifSize, Samples: 2,
			Yaw: yaw, Pitch: 0.28, Dist: 4.4, FOV: 30,
		})
		pal := image.NewPaletted(frame.Bounds(), webSafePalette())
		draw.Draw(pal, frame.Bounds(), frame, image.Point{}, draw.Over)
		anim.Image = append(anim.Image, pal)
		anim.Delay = append(anim.Delay, 7)
	}
	gifFile, err := os.Create(filepath.Join("artifacts", "parallax.gif"))
	if err != nil {
		log.Fatal(err)
	}
	defer gifFile.Close()
	if err := gif.EncodeAll(gifFile, &anim); err != nil {
		log.Fatal(err)
	}

	// Also export three representative orbiting angles as a PNG strip,
	// so the parallax is visible in a still document.
	strip := image.NewRGBA(image.Rect(0, 0, gifSize*3, gifSize))
	for i, f := range []int{0, gifFrames / 3, 2 * gifFrames / 3} {
		yaw := 2 * float64(f) / gifFrames * 3.141592653589793
		frame := Render(included, RenderConfig{
			Width: gifSize, Height: gifSize, Samples: aaSamples,
			Yaw: yaw, Pitch: 0.28, Dist: 4.4, FOV: 30,
		})
		draw.Draw(strip,
			image.Rect(i*gifSize, 0, (i+1)*gifSize, gifSize),
			frame, image.Point{}, draw.Src)
	}
	writePNG(filepath.Join("artifacts", "parallax.png"), strip)

	log.Printf("done in %s", time.Since(start).Round(time.Millisecond))
}

func writePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

// webSafePalette builds a 6-level-per-channel cube (216 colours) plus a
// neutral ramp, using only the standard library's colour package.
func webSafePalette() color.Palette {
	var pal color.Palette
	for r := 0; r < 6; r++ {
		for g := 0; g < 6; g++ {
			for b := 0; b < 6; b++ {
				pal = append(pal, color.RGBA{
					R: uint8(r * 51), G: uint8(g * 51), B: uint8(b * 51), A: 255,
				})
			}
		}
	}
	for i := 0; i < 40; i++ {
		v := uint8(i * 255 / 39)
		pal = append(pal, color.RGBA{R: v, G: v, B: v, A: 255})
	}
	return pal
}
