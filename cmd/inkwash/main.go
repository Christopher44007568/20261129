package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"inkwash/internal/inkwash"
)

func main() {
	out := flag.String("out", "artifacts", "directory for rendered PNG files")
	sceneName := flag.String("scene", "all", "all, landscape, rocks, or mist")
	width := flag.Int("width", 1600, "image width")
	height := flag.Int("height", 1000, "image height")
	flag.Parse()

	names := inkwash.SceneNames()
	if *sceneName != "all" {
		names = []string{*sceneName}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, name := range names {
		img, err := inkwash.RenderScene(name, *width, *height)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		path := filepath.Join(*out, name+".png")
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		err = inkwash.WritePNG(f, img)
		closeErr := f.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if closeErr != nil {
			fmt.Fprintln(os.Stderr, closeErr)
			os.Exit(1)
		}
		fmt.Println(path)
	}
}
