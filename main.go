package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "dist", "output directory for PNG assets")
	flag.Parse()

	if err := renderOutputs(*outDir); err != nil {
		fmt.Fprintf(os.Stderr, "render: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("rendered optical icon sheets to %s\n", filepath.Clean(*outDir))
	fmt.Println("  optical-icons.png  16 / 24 / 48 px side-by-side + focus crops")
	fmt.Println("  optical-zooms.png  8-20x nearest-neighbor detail inspection")
	fmt.Println("  native-*/           individual PNGs at their true pixel size")
}
