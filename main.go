package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"occlusionaudit/internal/occlusion"
	"occlusionaudit/internal/render"
)

func main() {
	outDir := flag.String("out", "artifacts", "directory for generated PNG and JSON artifacts")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output directory: %v\n", err)
		os.Exit(1)
	}

	run := occlusion.Simulate(occlusion.DefaultConfig())
	if err := occlusion.WriteReport(filepath.Join(*outDir, "report.json"), run); err != nil {
		fmt.Fprintf(os.Stderr, "write report: %v\n", err)
		os.Exit(1)
	}
	if err := render.WriteArtifacts(*outDir, run); err != nil {
		fmt.Fprintf(os.Stderr, "render artifacts: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("safe false culls: %d; legacy false culls: %d\n",
		run.Report.Summary.SafeFalseCullCount,
		run.Report.Summary.NaiveFalseCullCount)
}
