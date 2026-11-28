package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	width := flag.Int("width", 1600, "panorama width")
	height := flag.Int("height", 800, "panorama height")
	yawDeg := flag.Float64("yaw", 3.0, "camera yaw change in degrees")
	translateX := flag.Float64("tx", 0.28, "camera translation to the right in metres")
	flag.Parse()

	if *width < 320 || *height < 160 || *width%2 != 0 || *height%2 != 0 {
		fmt.Fprintln(os.Stderr, "width/height must be even and at least 320x160")
		os.Exit(2)
	}
	if math.Abs(*yawDeg) > 12 {
		fmt.Fprintln(os.Stderr, "yaw must stay within +/-12 degrees for this small-pan demo")
		os.Exit(2)
	}

	fmt.Printf("building %dx%d RGBD panorama...\n", *width, *height)
	source := BuildScene(*width, *height)
	cam := Camera{
		Yaw:      *yawDeg * math.Pi / 180,
		Position: Vec3{X: *translateX},
	}
	fmt.Println("forward-warping with per-pixel parallax...")
	warped := WarpPanorama(source, cam)
	holes := AnalyzeHoles(warped.Valid, warped.W, warped.H)
	fmt.Printf("detected %d uncovered pixels in %d components\n", holes.TotalPixels, holes.Components)

	fmt.Println("filling disocclusions from depth-aware edge strips...")
	filled := EdgeExtend(warped)
	if filled.Stats.RemainingPixels != 0 {
		fmt.Fprintf(os.Stderr, "fill left %d uncovered pixels\n", filled.Stats.RemainingPixels)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	raw := warped.Image()
	sourceImg := source.ToImage()
	mask := warped.HoleMaskImage()
	overlay := holesOverlay(raw, warped.Valid, warped.W, warped.H)
	fillImg := fillResultImage(filled)
	depthImg := depthMapImage(source)
	sourceMap := fillSourceMap(filled, overlay)
	comparison := makeComparison(sourceImg, raw, overlay, mask, fillImg, holes, *yawDeg)

	if err := savePNG(filepath.Join(*outDir, "original.png"), sourceImg); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "panned.png"), raw); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "hole_mask.png"), mask); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "filled.png"), fillImg); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "depth.png"), depthImg); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "fill_sources.png"), sourceMap); err != nil {
		exitErr(err)
	}
	if err := savePNG(filepath.Join(*outDir, "comparison.png"), comparison); err != nil {
		exitErr(err)
	}

	report := buildReport(source, cam, holes, filled.Stats)
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		exitErr(err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(*outDir, "report.json"), data, 0o644); err != nil {
		exitErr(err)
	}

	fmt.Printf("wrote 7 PNGs and report.json to %s\n", *outDir)
	fmt.Printf("holes: %.3f%%, filled: %d, remaining: %d, horizon deviation: %.4f px\n",
		holes.Fraction*100, filled.Stats.FilledPixels, filled.Stats.RemainingPixels,
		report.Horizon.MaxDeviationPx)
	for _, sample := range report.Parallax {
		fmt.Printf("  %-16s depth %6.1f m  shift %7.2f px  relative %7.2f px\n",
			sample.Layer, sample.DepthMeters, sample.ShiftPixels, sample.RelativeToFarPx)
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
