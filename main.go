package main

import (
	"fmt"
	"os"
)

func main() {
	outDir := "artifacts"
	scenes := []*Scene{dryCornerScene(), wetBaseScene(), roofScene()}
	for _, sc := range scenes {
		path, err := sc.Render(outDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "render %s failed: %v\n", sc.Name, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
