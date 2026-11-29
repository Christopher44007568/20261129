package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"partmap/internal/engine"
	"partmap/internal/report"
)

// editSlot is the slot recolored by the isolation probe. Slot 2 belongs to
// instance 2 (battery-door); in the buggy batch it is bound by instance 3.
const editSlot = 2

var editColor = color.RGBA{R: 0xFF, G: 0xD7, B: 0x00, A: 0xFF}

func main() {
	outDir := "output"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := run(outDir); err != nil {
		fmt.Fprintln(os.Stderr, "partmap:", err)
		os.Exit(1)
	}
}

func run(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	scene := engine.NewDemoScene()
	audit := engine.BuildAudit(scene)
	renderer := engine.NewRenderer(scene, audit)

	correct := renderer.RenderCorrect()
	buggy := renderer.RenderBuggy()
	heat, heatStats := renderer.Heatmap(correct, buggy)

	correctProbe := engine.ProbeEdit(scene, audit, editSlot, editSlot, editColor, false)
	buggyProbe := engine.ProbeEdit(scene, audit, editSlot, editSlot, editColor, true)

	editedCorrectScene := engine.WithSlotColor(scene, editSlot, editColor)
	editedCorrect := engine.NewRenderer(editedCorrectScene, audit).RenderCorrect()
	editedBuggy := engine.NewRenderer(editedCorrectScene, audit).RenderBuggy()

	pngs := map[string]string{}
	type imageJob struct {
		name string
		img  image.Image
	}
	jobs := []imageJob{
		{"01_correct_mapping.png", correct},
		{"02_buggy_mapping.png", buggy},
		{"03_difference_heatmap.png", heat},
		{"04_edit_correct_mapping.png", editedCorrect},
		{"05_edit_buggy_mapping.png", editedBuggy},
	}
	for _, job := range jobs {
		path := filepath.Join(outDir, job.name)
		if err := writePNG(path, job.img); err != nil {
			return err
		}
		pngs[job.name] = path
	}

	mdPath := filepath.Join(outDir, "report.md")
	md, err := os.Create(mdPath)
	if err != nil {
		return err
	}
	defer md.Close()
	report.WriteMarkdown(md, audit, heatStats, correctProbe, buggyProbe, pngs)

	jsonPath := filepath.Join(outDir, "summary.json")
	jf, err := os.Create(jsonPath)
	if err != nil {
		return err
	}
	defer jf.Close()
	if err := report.WriteJSON(jf, audit, heatStats, correctProbe, buggyProbe); err != nil {
		return err
	}

	printConsole(audit, correctProbe, buggyProbe, mdPath, jsonPath, outDir)

	// The correct-mapping invariant must always hold; a regression here fails
	// the run in CI even if nobody opens the report.
	if !correctProbe.Isolated {
		return fmt.Errorf("slot edit leaked beyond target instance under correct mapping")
	}
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return engine.WritePNG(f, img)
}
