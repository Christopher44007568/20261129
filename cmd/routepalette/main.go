package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"routepalette/internal/colorlab"
	"routepalette/internal/palette"
	"routepalette/internal/render"
)

func main() {
	spaceName := flag.String("space", "oklch", "palette color space: oklch or cielch")
	output := flag.String("out", "", "output PNG path (default: artifacts/route-safety-<space>.png)")
	flag.Parse()

	space, err := colorlab.ParseSpace(*spaceName)
	must(err)
	p := palette.New(space)
	must(p.Validate())

	path := *output
	if path == "" {
		path = filepath.Join("artifacts", "route-safety-"+string(space)+".png")
	}
	must(os.MkdirAll(filepath.Dir(path), 0o755))

	img, err := render.Sheet(p)
	must(err)
	file, err := os.Create(path)
	must(err)
	defer file.Close()
	must(png.Encode(file, img))

	fmt.Printf("wrote %s (%dx%d), palette=%s\n", path, img.Bounds().Dx(), img.Bounds().Dy(), space.Label())
	fmt.Printf("minimum L* gap: %.1f; minimum grayscale contrast: %.2f\n", p.MinDeltaLStar(), p.MinGrayContrast())
	for _, kind := range []colorlab.CVD{colorlab.Protanopia, colorlab.Deuteranopia, colorlab.Tritanopia} {
		fmt.Printf("%-12s min Lab distance: %.1f\n", kind, p.MinDeltaE(kind))
	}
	for _, cat := range p.Categories {
		fmt.Printf("  %s %-7s %-7s width=%2.0f  lum=%.3f\n",
			cat.ID, cat.Name, cat.Color.Hex(), cat.Width, cat.Color.Luminance())
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
