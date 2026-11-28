package main

import (
	"flag"
	"fmt"
	"os"

	"mapview/mapview"
)

func main() {
	out := flag.String("out", "out", "directory for SVG, JSON, and HTML output")
	flag.Parse()

	result, err := mapview.RenderSet(*out, mapview.SampleMap(), mapview.SampleViews())
	if err != nil {
		fmt.Fprintln(os.Stderr, "mapview:", err)
		os.Exit(1)
	}
	for _, layout := range result.Layouts {
		fmt.Printf("%s: %d labels visible, %d hidden\n",
			layout.View.ID, len(layout.Labels), len(layout.Hidden))
	}
	fmt.Printf("wrote %d files to %s\n", len(result.Files), result.Directory)
}
