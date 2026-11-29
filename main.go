package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	viewW   = 320
	viewH   = 180
	eyeHalf = 0.0325 // half interpupillary distance
)

var pathStops = []float64{-150, -90, -30, 30, 90, 150}

func main() {
	outDir := filepath.Join("artifacts", "preview")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}
	sc := buildScene()

	// Two local probes straddling the gallery junction.
	probeA := NewProbe("probe-a", V(5.881274249172669, 1.38, -1.7980859840448313), 18.5, 64)
	probeB := NewProbe("probe-b", V(5.881274249172669, 1.38, 1.7980859840448313), 18.5, 64)
	probes := []*Probe{probeA, probeB}
	for _, p := range probes {
		p.Capture(sc)
		fmt.Printf("captured %s (%dx%dx6)\n", p.Name, p.Res, p.Res)
	}
	rn := &Renderer{sc: sc, probes: probes}

	// Ring path walkthrough sheet (left eye, six stops).
	ringSheet := renderRingSheet(rn)
	ringPath := filepath.Join(outDir, "ring_path.png")
	if err := savePNG(ringPath, ringSheet); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", ringPath)

	// Feature sheet at the stop facing the probe junction.
	featSheet, st := renderFeatureSheet(rn, -30)
	featPath := filepath.Join(outDir, "reflection_features.png")
	if err := savePNG(featPath, featSheet); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", featPath)

	st.Scene = "annular gallery / reflective stone and art panels"
	st.ProbeA = probeStat(probeA)
	st.ProbeB = probeStat(probeB)
	st.PathStops = len(pathStops)
	st.OutputFiles = []string{
		"artifacts/preview/reflection_features.png",
		"artifacts/preview/ring_path.png",
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		fatal(err)
	}
	statsPath := filepath.Join(outDir, "render_stats.json")
	if err := os.WriteFile(statsPath, data, 0o644); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", statsPath)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
