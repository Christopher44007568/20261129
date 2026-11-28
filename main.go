package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	outputDir := flag.String("out", "output", "directory for generated PNG and gallery assets")
	serveAddr := flag.String("serve", "", "optional HTTP address, for example :8080")
	flag.Parse()

	results, err := generateAssets(*outputDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	indexPath, _ := filepath.Abs(filepath.Join(*outputDir, "index.html"))
	fmt.Printf("source  %s\n", filepath.Join(*outputDir, "source.png"))
	for _, result := range results {
		fmt.Printf("%3d x %-3d  native=%s  view=%s  colours=%d\n",
			result.target.w, result.target.h, result.native, result.magnified, result.colors)
	}
	fmt.Printf("gallery %s\n", indexPath)

	if *serveAddr != "" {
		handler := http.FileServer(http.Dir(*outputDir))
		fmt.Printf("serving %s at http://localhost%s\n", *outputDir, *serveAddr)
		if err := http.ListenAndServe(*serveAddr, handler); err != nil {
			fmt.Fprintln(os.Stderr, "serve:", err)
			os.Exit(1)
		}
	}
}
