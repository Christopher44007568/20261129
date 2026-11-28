package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

func main() {
	width := flag.Int("width", 512, "main view width")
	height := flag.Int("height", 384, "main view height")
	ss := flag.Int("ss", 2, "supersampling factor per axis")
	shadowRes := flag.Int("shadow", 512, "shadow map resolution")
	outDir := flag.String("out", "artifacts", "artifact output directory")
	flag.Parse()
	if *width < 64 || *height < 64 || *ss < 1 || *shadowRes < 64 {
		fmt.Fprintln(os.Stderr, "invalid render size")
		os.Exit(2)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	objects, ground := buildScene(20261129)
	th := frameThresholds()
	imgPaths := []string{
		filepath.Join(*outDir, "view_before.png"),
		filepath.Join(*outDir, "view_after.png"),
		filepath.Join(*outDir, "shadow_before.png"),
		filepath.Join(*outDir, "shadow_after.png"),
	}
	start := time.Now()

	planFrame(objects, newCamera(1, 1), th, false)
	beforeBatches := collectShadowCasters(objects, false)

	planFrame(objects, newCamera(1, 1), th, true)
	afterBatches := collectShadowCasters(objects, true)
	commonRig := fitShadowRig(*shadowRes, *shadowRes, beforeBatches, afterBatches)
	beforeRig, beforeShadow := renderShadowMapWithRig(beforeBatches, cloneShadowRig(commonRig))
	beforeView := renderMainView(objects, ground, beforeRig, *width, *height, *ss)
	afterRig, afterShadow := renderShadowMapWithRig(afterBatches, cloneShadowRig(commonRig))
	afterView := renderMainView(objects, ground, afterRig, *width, *height, *ss)

	images := []image.Image{
		beforeView.Image, afterView.Image,
		shadowMapImage(beforeRig), shadowMapImage(afterRig),
	}
	for i, path := range imgPaths {
		if err := writePNG(path, images[i]); err != nil {
			fmt.Fprintln(os.Stderr, path, err)
			os.Exit(1)
		}
	}
	beforeReport := summarizeMode("before-highpoly-shadow", beforeShadow, beforeView.Stats, objects, beforeBatches, false)
	afterReport := summarizeMode("after-separate-shadow-lod", afterShadow, afterView.Stats, objects, afterBatches, true)
	report := CostReport{
		After: afterReport, Before: beforeReport,
		Score:     ScorePair{Before: beforeReport.TotalCost.Cost, After: afterReport.TotalCost.Cost},
		Artifacts: imgPaths,
	}
	if err := writeCostReport(filepath.Join(*outDir, "cost_report.json"), report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := writeMarkdown(filepath.Join(*outDir, "report.md"), report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("shadow triangles: %d -> %d (%.1f%%)\n",
		beforeShadow.TrianglesIn, afterShadow.TrianglesIn,
		percentNum(beforeShadow.TrianglesIn, afterShadow.TrianglesIn))
	fmt.Printf("full-frame weighted cost: %.1f -> %.1f (%.1f%%)\n",
		beforeReport.TotalCost.Cost, afterReport.TotalCost.Cost,
		percentNumFloat(beforeReport.TotalCost.Cost, afterReport.TotalCost.Cost))
	fmt.Printf("wrote %s in %.2fs\n", *outDir, time.Since(start).Seconds())
}

func percentNum(a, b int) float64 {
	if a == 0 {
		return 0
	}
	return float64(b-a) / float64(a) * 100
}

func percentNumFloat(a, b float64) float64 {
	if a == 0 {
		return 0
	}
	return (b - a) / a * 100
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 64*1024)
	encErr := png.Encode(w, img)
	flushErr := w.Flush()
	closeErr := f.Close()
	if encErr != nil {
		return encErr
	}
	if flushErr != nil {
		return flushErr
	}
	return closeErr
}
