package main

import (
	"fmt"
	"math"
	"os"
)

const (
	levelCount  = 5
	baseSpacing = 1.0
	imgSize     = 900
)

var (
	skyTop    = RGB{0.45, 0.62, 0.82}
	skyBottom = RGB{0.78, 0.86, 0.92}
	seamColor = RGB{1.0, 0.85, 0.10}
	crackRed  = RGB{0.95, 0.10, 0.08}
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	terrain := NewTerrain()
	center := Vec3{X: 24, Y: 0, Z: -18}

	cm := BuildClipmap(terrain, center.X, center.Z, levelCount, baseSpacing, true)
	cm.ComputeNormals()

	if err := renderTopDown(terrain, cm); err != nil {
		return err
	}
	if err := renderOblique(terrain, cm); err != nil {
		return err
	}
	if err := renderCrackHighlight(terrain, center); err != nil {
		return err
	}
	report, err := renderSlipTest(terrain)
	if err != nil {
		return err
	}

	report += cm.textReport()
	if err := os.WriteFile("artifacts/report.txt", []byte(report), 0o644); err != nil {
		return err
	}
	fmt.Print(report)
	return nil
}

func renderTopDown(t *Terrain, cm *Clipmap) error {
	cam := Camera{
		Eye:         Vec3{cm.Center.X, 220, cm.Center.Z},
		Target:      cm.Center,
		Up:          Vec3{0, 0, -1},
		Width:       imgSize,
		Height:      imgSize,
		OrthoHeight: 275,
		Near:        1,
		Far:         450,
	}
	fb := NewFramebuffer(cam)
	fb.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fb.DrawClipmap(cm)
	highlightSeams(fb, cm, false)
	return SavePNG("artifacts/topdown.png", fb.Present())
}

func renderOblique(t *Terrain, cm *Clipmap) error {
	cam := Camera{
		Eye:    Vec3{cm.Center.X + 115, 95, cm.Center.Z + 115},
		Target: cm.Center,
		Up:     Vec3{0, 1, 0},
		Width:  imgSize,
		Height: imgSize,
		FOVY:   0.9,
		Near:   1,
		Far:    450,
	}
	fb := NewFramebuffer(cam)
	fb.SkyFill(skyTop, skyBottom)
	fb.DrawClipmap(cm)
	highlightSeams(fb, cm, false)
	return SavePNG("artifacts/oblique.png", fb.Present())
}

// highlightSeams draws the cross-level boundary loops and, when requested,
// red discs sized by the measured T-junction gap.
func highlightSeams(fb *Framebuffer, cm *Clipmap, showGaps bool) {
	for _, s := range cm.Seams {
		fb.DrawWorldLine(s.A, s.B, seamColor, 1)
		if showGaps {
			p, ok := fb.projectPoint(s.Mid)
			if ok {
				radius := 2 + int(math.Round(s.Gap*2.2))
				fb.DrawDisc(p, radius, crackRed)
			}
		}
	}
}
