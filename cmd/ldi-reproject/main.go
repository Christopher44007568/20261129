package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	ldi "ldi-reproject"
)

type runConfig struct {
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Focal      float64 `json:"focal"`
	YawDegrees float64 `json:"yaw_degrees"`
	PitchDeg   float64 `json:"pitch_degrees"`
	DX         float64 `json:"dx"`
	DY         float64 `json:"dy"`
	DZ         float64 `json:"dz"`
	Splat      int     `json:"splat_radius"`
	FillRadius int     `json:"fill_radius"`
}

type report struct {
	Config       runConfig         `json:"config"`
	TargetCamera ldi.Camera        `json:"target_camera"`
	Stats        ldi.WarpStats     `json:"stats"`
	HoleMask     holeMaskReport    `json:"hole_mask"`
	ElapsedMS    int64             `json:"elapsed_ms"`
	Files        map[string]string `json:"files"`
}

type holeMaskReport struct {
	Encoding string            `json:"encoding"`
	Legend   map[string]string `json:"legend"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ldi-reproject:", err)
		os.Exit(1)
	}
}

func run() error {
	var cfg runConfig
	var outDir string
	var disableFill bool
	flag.IntVar(&cfg.Width, "width", 640, "output width")
	flag.IntVar(&cfg.Height, "height", 480, "output height")
	flag.Float64Var(&cfg.Focal, "focal", 0, "focal length; 0 derives it from width")
	flag.Float64Var(&cfg.YawDegrees, "yaw", 4.5, "target camera yaw in degrees")
	flag.Float64Var(&cfg.PitchDeg, "pitch", -0.8, "target camera pitch in degrees")
	flag.Float64Var(&cfg.DX, "dx", 11, "target camera X displacement")
	flag.Float64Var(&cfg.DY, "dy", -1, "target camera Y displacement")
	flag.Float64Var(&cfg.DZ, "dz", 0, "target camera Z displacement")
	flag.IntVar(&cfg.Splat, "splat", 1, "minimum forward splat radius in pixels")
	flag.IntVar(&cfg.FillRadius, "fill-radius", 40, "maximum enclosed-hole fallback radius")
	flag.BoolVar(&disableFill, "no-fill", false, "disable enclosed-hole fallback")
	flag.StringVar(&outDir, "out", "out", "output directory")
	flag.Parse()

	if cfg.Width < 32 || cfg.Height < 32 {
		return fmt.Errorf("width and height must be at least 32")
	}
	if cfg.Width > 4096 || cfg.Height > 4096 {
		return fmt.Errorf("width and height must not exceed 4096")
	}
	if cfg.Focal == 0 {
		cfg.Focal = float64(cfg.Width) * 0.8125
	}
	if cfg.Focal <= 0 {
		return fmt.Errorf("focal must be positive")
	}
	if cfg.Splat < 0 || cfg.FillRadius < 0 {
		return fmt.Errorf("splat and fill-radius must not be negative")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	sourceCam := ldi.NewCamera(cfg.Width, cfg.Height, cfg.Focal)
	targetCam := sourceCam
	targetCam.Position = ldi.Vec3{X: cfg.DX, Y: cfg.DY, Z: cfg.DZ}
	targetCam.Yaw = cfg.YawDegrees * math.Pi / 180
	targetCam.Pitch = cfg.PitchDeg * math.Pi / 180

	start := time.Now()
	ldiImage := ldi.BuildDemoLDI(sourceCam)
	warpCfg := ldi.DefaultWarpConfig()
	warpCfg.SplatRadius = cfg.Splat
	warpCfg.MaxFillRadius = cfg.FillRadius
	warpCfg.FillEnclosed = !disableFill
	warped := ldi.WarpLDI(ldiImage, sourceCam, targetCam, warpCfg)

	original := ldi.CompositeSource(ldiImage)
	target := ldi.TargetImage(warped, warpCfg.BackgroundRGBA)
	holes := ldi.HoleMaskImage(warped)

	files := map[string]string{
		"original": "original.png",
		"target":   "target.png",
		"holes":    "holes.png",
		"report":   "report.json",
	}
	if err := writePNG(filepath.Join(outDir, files["original"]), original); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, files["target"]), target); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, files["holes"]), holes); err != nil {
		return err
	}

	rep := report{
		Config:       cfg,
		TargetCamera: targetCam,
		Stats:        warped.Stats,
		HoleMask: holeMaskReport{
			Encoding: "RGB = source-layer palette color; dimmed hue = nearest-neighbor fallback; red = unresolved; dark = no hole",
			Legend: map[string]string{
				"layer 0": ldi.PaletteHex(0),
				"layer 1": ldi.PaletteHex(1),
				"layer 2": ldi.PaletteHex(2),
				"layer 3": ldi.PaletteHex(3),
			},
		},
		ElapsedMS: time.Since(start).Milliseconds(),
		Files:     files,
	}
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(filepath.Join(outDir, files["report"]), raw, 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	fmt.Printf("wrote %s: %d hidden-layer pixels, %d fallback pixels, %d unresolved holes, %dms\n",
		outDir, warped.Stats.HiddenLayerPixels, warped.Stats.FallbackPixels,
		warped.Stats.UnresolvedPixels, time.Since(start).Milliseconds())
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}
