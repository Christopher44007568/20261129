package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "out", "directory for rendered PNG frames")
	width := flag.Int("width", 1280, "output width in pixels")
	height := flag.Int("height", 720, "output height in pixels")
	scale := flag.Int("scale", 2, "internal supersampling factor")
	sheet := flag.Bool("sheet", true, "write a three-frame contact sheet")
	flag.Parse()

	if *width < 640 || *height < 360 {
		fmt.Fprintln(os.Stderr, "width/height must be at least 640x360")
		os.Exit(2)
	}
	frames := BuildFrames()
	rendered := make([]*image.RGBA, 0, len(frames))
	for _, frame := range frames {
		canvas := RenderFrame(frame, *width, *height, *scale)
		path := filepath.Join(*outDir, frame.Phase.Name()+".png")
		if err := canvas.SavePNG(path); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
			os.Exit(1)
		}
		rendered = append(rendered, canvas.Downsample())
		fmt.Printf("%-6s speed=%7.2f effect=%.3f lines=%3d -> %s\n",
			frame.Phase.Name(), frame.Motion.Speed(), frame.Motion.Effect,
			len(frame.Lines), path)
	}
	if *sheet {
		path := filepath.Join(*outDir, "contact-sheet.png")
		if err := writePNG(path, makeContactSheet(rendered, *width, *height)); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
			os.Exit(1)
		}
		fmt.Printf("contact sheet -> %s\n", path)
	}
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
