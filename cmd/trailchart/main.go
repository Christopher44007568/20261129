// Command trailchart renders three frame sets demonstrating an adjustable
// motion trail: low speed, high speed, and trail disabled. Each set ends with
// pause frames so the rapid rest-convergence behavior is visible.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"trailchart/internal/render"
	"trailchart/internal/trail"
)

const (
	canvasW = 560
	canvasH = 300
	margin  = 40
)

type groupSpec struct {
	name  string
	step  float64 // pixels advanced per moving frame
	trail trail.Config
}

// position returns the subject position for frame index i. From pauseAt on it
// stays fixed, modeling a paused animation.
func position(i, pauseAt int, step float64) trail.Point {
	moving := i
	if moving > pauseAt {
		moving = pauseAt
	}
	x := margin + step*float64(moving)
	if maxX := float64(canvasW - margin); x > maxX {
		x = maxX
	}
	y := float64(canvasH)/2 + 70*math.Sin(2*math.Pi*(x-margin)/90.0)
	return trail.Point{X: x, Y: y}
}

func main() {
	out := flag.String("out", "artifacts/frames", "output directory for frame sets")
	length := flag.Int("length", 24, "trail length in samples (0 disables the trail)")
	decay := flag.Float64("decay", 0.82, "per-frame strength decay while moving")
	restThreshold := flag.Float64("rest-threshold", 2.0, "speed below which the subject is treated as paused")
	restDecay := flag.Float64("rest-decay", 0.35, "per-frame strength decay while paused")
	frames := flag.Int("frames", 28, "total frames rendered per group")
	pauseAt := flag.Int("pause-at", 20, "frame index at which the subject stops moving")
	flag.Parse()

	base := trail.Config{
		MaxLength:     *length,
		Decay:         *decay,
		RestThreshold: *restThreshold,
		RestDecay:     *restDecay,
		StrengthFloor: 0.01,
	}
	off := base
	off.MaxLength = 0

	groups := []groupSpec{
		{name: "low_speed", step: 9, trail: base},
		{name: "high_speed", step: 22, trail: base},
		{name: "off", step: 22, trail: off},
	}

	style := render.DefaultStyle()
	manifest := make([]string, 0, 64)
	manifest = append(manifest,
		fmt.Sprintf("canvas=%dx%d frames=%d pause_at=%d", canvasW, canvasH, *frames, *pauseAt),
		fmt.Sprintf("trail: length=%d decay=%.3f rest_threshold=%.3f rest_decay=%.3f floor=%.3f",
			base.MaxLength, base.Decay, base.RestThreshold, base.RestDecay, base.StrengthFloor),
		"",
	)

	for _, g := range groups {
		dir := filepath.Join(*out, g.name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fatal(err)
		}
		tr := trail.New(g.trail)
		manifest = append(manifest,
			fmt.Sprintf("[%s] step=%.1f enabled=%t", g.name, g.step, tr.Enabled()))

		for i := 0; i < *frames; i++ {
			pos := position(i, *pauseAt, g.step)
			tr.Update(pos)

			canvas := render.NewCanvas(canvasW, canvasH, style.Background)
			canvas.DrawGrid(40, style.Grid)
			canvas.DrawTrail(tr.Ordered(), style)
			canvas.DrawSubject(pos, style)

			file := filepath.Join(dir, fmt.Sprintf("frame_%02d.png", i))
			if err := render.SavePNG(file, canvas.Image()); err != nil {
				fatal(err)
			}
			manifest = append(manifest, fmt.Sprintf(
				"  %s speed=%6.2f resting=%-5v samples=%2d",
				filepath.Base(file), tr.LastSpeed(), tr.Resting(), tr.Len()))
		}
		manifest = append(manifest, "")
	}

	manifestPath := filepath.Join(*out, "manifest.txt")
	if err := os.WriteFile(manifestPath, []byte(joinLines(manifest)), 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("wrote %d frame sets to %s\nmanifest: %s\n", len(groups), *out, manifestPath)
}

func joinLines(lines []string) string {
	out := ""
	for _, l := range lines {
		out += l + "\n"
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "trailchart:", err)
	os.Exit(1)
}
