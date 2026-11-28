package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "artifacts", "directory for PNG and JSON artifacts")
	flag.Parse()

	graph := demoGraph()
	analysis := Analyze(graph)
	programs := make(map[string]*MaterialProgram)
	for _, out := range analysis.Outputs {
		if !out.Valid {
			continue
		}
		program, err := CompileMaterial(graph, out.NodeID)
		if err != nil {
			log.Fatalf("compile %s: %v", out.NodeID, err)
		}
		programs[out.NodeID] = program
	}

	pruned, removed := PruneDead(graph)
	beforeProgram, err := CompileMaterial(graph, "outA")
	if err != nil {
		log.Fatalf("compile pre-prune material: %v", err)
	}
	afterProgram, err := CompileMaterial(pruned, "outA")
	if err != nil {
		log.Fatalf("compile post-prune material: %v", err)
	}
	beforeImage := RenderMaterialImage(beforeProgram, "valid", colGreen, 360)
	afterImage := RenderMaterialImage(afterProgram, "valid", colGreen, 360)
	proof := PruneProof{
		BeforeProgram: beforeProgram,
		AfterProgram:  afterProgram,
		BeforeHash:    hashImage(beforeImage),
		AfterHash:     hashImage(afterImage),
		PixelDelta:    pixelDelta(beforeImage, afterImage),
		Removed:       removed,
	}

	previewSpecs := []struct {
		name   string
		mode   string
		accent RGBA
		output string
	}{
		{"preview_valid.png", "valid", colGreen, "outA"},
		{"preview_error_cycle.png", "diagnostic-cycle", colRed, "outB"},
		{"preview_error_type.png", "diagnostic-type", colAmber, "outC"},
	}
	var previewJSON []jsonPreview
	for _, spec := range previewSpecs {
		img := RenderMaterialImage(programs[spec.output], spec.mode, spec.accent, 360)
		if err := savePNG(filepath.Join(*outDir, spec.name), img); err != nil {
			log.Fatalf("save %s: %v", spec.name, err)
		}
		stats := inspectImage(img, spec.accent)
		previewJSON = append(previewJSON, jsonPreview{
			File: spec.name, Mode: spec.mode,
			NonBackground: stats.NonBackground, Distinct: stats.Distinct,
			AccentPixels: stats.Accent,
		})
	}
	if err := savePNG(filepath.Join(*outDir, "prune_before.png"), beforeImage); err != nil {
		log.Fatalf("save prune_before: %v", err)
	}
	if err := savePNG(filepath.Join(*outDir, "prune_after.png"), afterImage); err != nil {
		log.Fatalf("save prune_after: %v", err)
	}

	dashboard := BuildDashboard(graph, analysis, programs, proof)
	if err := savePNG(filepath.Join(*outDir, "material_diagnostics.png"), dashboard); err != nil {
		log.Fatalf("save dashboard: %v", err)
	}
	report := makeJSONReport(graph, analysis, proof, previewJSON)
	if err := writeJSON(filepath.Join(*outDir, "report.json"), report); err != nil {
		log.Fatalf("write report: %v", err)
	}

	fmt.Printf("outputs=%d valid=%d blocked=%d\n",
		report.Summary.Outputs, report.Summary.ValidOutputs, report.Summary.BlockedOutputs)
	fmt.Printf("cycleGroups=%d cycleNodes=%d typeErrors=%d deadNodes=%d\n",
		report.Summary.CycleGroups, report.Summary.CycleNodes,
		report.Summary.TypeErrors, report.Summary.DeadNodes)
	fmt.Printf("allCycleNodesMarked=%v errorPreviewsFilled=%v pruneIdentical=%v pixelDelta=%d\n",
		report.Checks.AllCycleNodesMarked, report.Checks.ErrorPreviewsFilled,
		report.Checks.PrunePreservesValid, proof.PixelDelta)
}
