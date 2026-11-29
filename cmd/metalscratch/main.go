package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"metalscratch/internal/surface"
)

const (
	resolution   = 1024
	scratchCount = 430
	seed         = 0x5c7a2026
)

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	start := time.Now()
	rng := rand.New(rand.NewPCG(seed, seed^0xdeadbeef))
	noise := surface.NewHashGrid(seed)

	fmt.Println("building grooves and scratches...")
	grooves := surface.BuildGrooves()
	scratches := surface.BuildScratches(grooves, rng, scratchCount)
	hash := surface.BuildSpatialHash(grooves, scratches)

	fmt.Printf("evaluating height field (%d scratches)...\n", len(scratches))
	hf := surface.NewHeightField(resolution, noise)
	hf.Build(hash)

	fmt.Println("deriving normals...")
	nf := surface.BuildNormals(hf, 9.0)

	fmt.Println("simulating wet surface...")
	wetRng := rand.New(rand.NewPCG(seed^0x1234, seed^0x9abc))
	wf := surface.BuildWet(hf, wetRng)

	configs := []surface.LightConfig{
		surface.FrontLight(),
		surface.GrazingLight(),
		surface.WetLight(),
	}
	for _, cfg := range configs {
		fmt.Printf("rendering %s view...\n", cfg.Name)
		img := surface.Render(hf, nf, wf, cfg)
		if err := surface.SaveRender(filepath.Join(outDir, cfg.Name+".png"), img); err != nil {
			fatal(err)
		}
	}

	if err := surface.SaveHeight(filepath.Join(outDir, "height.png"), hf); err != nil {
		fatal(err)
	}
	if err := surface.SaveNormal(filepath.Join(outDir, "normal.png"), nf); err != nil {
		fatal(err)
	}
	if err := surface.SaveMaskSheet(filepath.Join(outDir, "mask_sheet.png"), hf); err != nil {
		fatal(err)
	}

	fmt.Printf("done in %s -> %s\n", time.Since(start).Round(time.Millisecond), outDir)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
