package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

type outputView struct {
	name string
	spec RenderSpec
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", DefaultWidth, "output width")
	height := flag.Int("height", DefaultHeight, "output height")
	ss := flag.Int("ss", 2, "supersampling factor")
	flag.Parse()

	if *width <= 0 || *height <= 0 || *ss <= 0 {
		fmt.Fprintln(os.Stderr, "width, height and ss must be positive")
		os.Exit(2)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	clip := NewSyntheticClip()
	front := NewPlayback(clip)
	front.SeekFrame(4)
	frontShot := front.Resolve(FrontCamera(), ScreenAtFrame(4))

	oblique := NewPlayback(clip)
	oblique.SeekFrame(15)
	obliqueShot := oblique.Resolve(ObliqueCamera(), ScreenAtFrame(15))

	pause := NewPlayback(clip)
	pause.SeekFrame(9)
	pausedShot := pause.Pause(PauseCamera(), ScreenAtFrame(9))

	renderer := NewRenderer(*width, *height, *ss)
	views := []outputView{
		{
			name: "front.png",
			spec: RenderSpec{
				Shot: frontShot, Title: "FRONT VIEW",
				Border: color.RGBA{255, 148, 40, 255},
			},
		},
		{
			name: "oblique.png",
			spec: RenderSpec{
				Shot: obliqueShot, Title: "OBLIQUE VIEW",
				Border: color.RGBA{34, 255, 92, 255},
			},
		},
		{
			name: "paused.png",
			spec: RenderSpec{
				Shot: pausedShot, Title: "PAUSED",
				Border: color.RGBA{210, 255, 48, 255},
			},
		},
	}

	pausedImage := renderer.Render(views[2].spec)
	pause.Advance(1.0)
	cutShot := pause.Resolve(ObliqueCamera(), ScreenAtFrame(15))
	if cutShot != pausedShot {
		fmt.Fprintln(os.Stderr, "pause invariant failed: camera cut changed the frozen shot")
		os.Exit(1)
	}
	cutImage := renderer.Render(RenderSpec{
		Shot: cutShot, Title: "PAUSED",
		Border: views[2].spec.Border,
	})
	if !samePixels(pausedImage, cutImage) {
		fmt.Fprintln(os.Stderr, "pause invariant failed: camera cut changed rendered pixels")
		os.Exit(1)
	}

	for _, view := range views {
		img := renderer.Render(view.spec)
		path := filepath.Join(*outDir, view.name)
		if err := writePNG(path, img); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s  frame=%02d  size=%dx%d\n", path, view.spec.Shot.Frame, *width, *height)
	}
	fmt.Printf("pause frozen at frame %02d; rapid camera cut preserved texture and geometry\n", pausedShot.Frame)
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}

func samePixels(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
