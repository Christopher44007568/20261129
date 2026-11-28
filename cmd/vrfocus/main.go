package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"vrfocus"
)

type report struct {
	Config                 vrfocus.Config              `json:"config"`
	Scene                  sceneReport                 `json:"scene"`
	Calibration            vrfocus.ResolvedCalibration `json:"calibration"`
	TargetLeftPx           vrfocus.Vec2                `json:"target_left_px"`
	TargetRightPx          vrfocus.Vec2                `json:"target_right_px"`
	WorldTargetDisparityPx float64                     `json:"world_target_disparity_px"`
	CueResidualPx          float64                     `json:"cue_residual_disparity_px"`
	CueResidualDeg         float64                     `json:"cue_residual_disparity_deg"`
	TargetConvergenceDeg   float64                     `json:"target_convergence_deg"`
	CueWithinFusibleRange  bool                        `json:"cue_within_fusible_range"`
	Comfort                vrfocus.ComfortStats        `json:"comfort"`
	Cue                    vrfocus.FocusCue            `json:"cue"`
}

type sceneReport struct {
	FocusTarget vrfocus.Vec3 `json:"focus_target_m"`
	FocusRadius float64      `json:"focus_radius_m"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "vrfocus:", err)
		os.Exit(1)
	}
}

func run() error {
	defaults := vrfocus.DefaultConfig()
	width := flag.Int("width", defaults.Width, "render width per eye")
	height := flag.Int("height", defaults.Height, "render height per eye")
	focal := flag.Float64("focal", defaults.FocalPx, "focal length in pixels")
	ipd := flag.Float64("ipd", defaults.IPD, "interpupillary distance in meters")
	maxDisp := flag.Float64("max-disparity", defaults.MaxFusibleDisparityDeg, "horizontal cue-fusion limit in degrees")
	maxVert := flag.Float64("max-vertical-disparity", defaults.MaxVerticalDisparityDeg, "vertical cue-fusion limit in degrees")
	leftX := flag.Float64("left-x", 2.2, "left-eye cue correction x in pixels")
	leftY := flag.Float64("left-y", -0.35, "left-eye cue correction y in pixels")
	rightX := flag.Float64("right-x", -1.1, "right-eye cue correction x in pixels")
	rightY := flag.Float64("right-y", 0.20, "right-eye cue correction y in pixels")
	out := flag.String("out", "out", "output directory")
	flag.Parse()

	cfg := vrfocus.Config{
		Width:                   *width,
		Height:                  *height,
		FocalPx:                 *focal,
		IPD:                     *ipd,
		MaxFusibleDisparityDeg:  *maxDisp,
		MaxVerticalDisparityDeg: *maxVert,
	}
	scene := vrfocus.DefaultScene()
	cue := vrfocus.DefaultFocusCue()
	cal := vrfocus.Calibration{
		Left:  vrfocus.Vec2{X: *leftX, Y: *leftY},
		Right: vrfocus.Vec2{X: *rightX, Y: *rightY},
	}

	result, err := vrfocus.Render(cfg, scene, cue, cal)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	outputs := []struct {
		name string
		img  image.Image
	}{
		{name: "left.png", img: result.Left.Image},
		{name: "right.png", img: result.Right.Image},
		{name: "comfort.png", img: result.Comfort},
	}
	for _, output := range outputs {
		if err := writePNG(filepath.Join(*out, output.name), output.img); err != nil {
			return err
		}
	}

	rep := report{
		Config:                 cfg,
		Scene:                  sceneReport{FocusTarget: scene.FocusTarget, FocusRadius: scene.FocusRadius},
		Calibration:            result.Calibration,
		TargetLeftPx:           result.TargetLeftPx,
		TargetRightPx:          result.TargetRightPx,
		WorldTargetDisparityPx: result.WorldTargetDisparityPx,
		CueResidualPx:          result.CueResidualDisparityPx,
		CueResidualDeg:         result.CueResidualDisparityDeg,
		TargetConvergenceDeg:   result.TargetConvergenceDeg,
		CueWithinFusibleRange:  result.CueWithinFusibleRange,
		Comfort:                result.ComfortStats,
		Cue:                    cue,
	}
	if err := writeJSON(filepath.Join(*out, "report.json"), rep); err != nil {
		return err
	}

	fmt.Printf("wrote %s/{left.png,right.png,comfort.png,report.json}\n", *out)
	fmt.Printf("cue residual: %.3f px (%.3f deg), limit %.3f px, clamped=%t\n",
		result.CueResidualDisparityPx,
		result.CueResidualDisparityDeg,
		result.Calibration.FusionLimitPx,
		result.Calibration.Clamped,
	)
	fmt.Printf("comfort: min=%.3f mean=%.3f max=%.3f below_0.5=%.1f%%\n",
		result.ComfortStats.Minimum,
		result.ComfortStats.Mean,
		result.ComfortStats.Maximum,
		result.ComfortStats.BelowHalfPct,
	)
	if !result.CueWithinFusibleRange {
		return fmt.Errorf("cue exceeds the configured fusible range")
	}
	return nil
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return nil
}

func writeJSON(path string, value any) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return nil
}
