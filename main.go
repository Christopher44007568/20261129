package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	outDir := flag.String("out", "artifacts", "directory for the three PNG renders")
	size := flag.Int("size", 600, "square image size in pixels")
	flag.Parse()

	if *size < 200 {
		log.Fatal("size must be at least 200 pixels")
	}
	if *size%2 != 0 {
		*size--
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	field := NewHeightField()
	start := time.Now()
	log.Printf("rendering fixed height field at %dx%d", *size, *size)
	if err := savePNG(filepath.Join(*outDir, "crests.png"), RenderCrests(field, *size)); err != nil {
		log.Fatal(err)
	}

	log.Printf("tracing refracted caustics for four light directions")
	if err := savePNG(filepath.Join(*outDir, "caustics.png"), RenderCausticsSheet(field, *size)); err != nil {
		log.Fatal(err)
	}

	log.Printf("rendering caustics-off baseline")
	if err := savePNG(filepath.Join(*outDir, "caustics_off.png"), RenderCausticsOffSheet(field, *size)); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote 3 renders to %s in %s\n", *outDir, time.Since(start).Round(time.Millisecond))
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
