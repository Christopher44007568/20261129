package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	out := flag.String("out", "artifacts", "output directory for PNG frames and reports")
	flag.Parse()

	if err := ExportAll(*out); err != nil {
		fmt.Fprintf(os.Stderr, "render HUD: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("rendered %d frames per mode to %s\n", FrameCount, *out)
	fmt.Println("  frames/*.png              color / grayscale / reduced animation frames")
	fmt.Println("  frames/*_contact_sheet.png 4x2 review sheets")
	fmt.Println("  frames/layer_*.png         isolated operational layers")
	fmt.Println("  hud_metrics.json           hierarchy, keep-out and contrast audit")
}
