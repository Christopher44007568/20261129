package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type manifest struct {
	Canvas           [2]int             `json:"canvas"`
	Frames           int                `json:"frames"`
	Modes            []string           `json:"modes"`
	CrosshairKeepout keepoutManifest    `json:"crosshairKeepout"`
	Layers           []layerManifest    `json:"layers"`
	Contrast         map[string]float64 `json:"criticalContrast"`
}

type keepoutManifest struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Radius float64 `json:"radius"`
}

type layerManifest struct {
	ID              string  `json:"id"`
	Priority        int     `json:"priority"`
	TypeScale       int     `json:"typeScale"`
	Opacity         float64 `json:"opacity"`
	Outline         int     `json:"outline"`
	MotionPriority  int     `json:"motionPriority"`
	MotionAmplitude float64 `json:"motionAmplitudePx"`
	Critical        bool    `json:"critical"`
}

func ExportAll(outRoot string) error {
	framesDir := filepath.Join(outRoot, "frames")
	if err := os.MkdirAll(framesDir, 0o755); err != nil {
		return err
	}
	modes := []Mode{ModeColor, ModeGrayscale, ModeReduced}
	for _, mode := range modes {
		var frames []*Canvas
		for i := 0; i < FrameCount; i++ {
			frame := RenderFrame(i, mode)
			frames = append(frames, frame)
			name := fmt.Sprintf("%s_frame_%02d.png", mode, i)
			if err := SavePNG(filepath.Join(framesDir, name), frame); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		sheet := buildContactSheet(frames)
		name := fmt.Sprintf("%s_contact_sheet.png", mode)
		if err := SavePNG(filepath.Join(framesDir, name), sheet); err != nil {
			return err
		}
		hero := fmt.Sprintf("hud_%s.png", mode)
		if err := SavePNG(filepath.Join(outRoot, hero), frames[0]); err != nil {
			return err
		}

		for _, id := range []LayerID{LayerWarning, LayerObjective, LayerAuxiliary, LayerCrosshair} {
			layer := RenderLayer(0, id, mode)
			layerName := fmt.Sprintf("layer_%s_%s.png", id, mode)
			if err := SavePNG(filepath.Join(framesDir, layerName), layer); err != nil {
				return err
			}
		}
	}
	if err := exportLayerSheet(framesDir); err != nil {
		return err
	}
	return exportManifest(filepath.Join(outRoot, "hud_metrics.json"))
}

func buildContactSheet(frames []*Canvas) *Canvas {
	cols := 4
	rows := (len(frames) + cols - 1) / cols
	sheet := NewCanvas(HUDWidth*cols, HUDHeight*rows)
	for i, frame := range frames {
		x := (i % cols) * HUDWidth
		y := (i / cols) * HUDHeight
		sheet.Composite(frame, x, y)
	}
	return sheet
}

func exportLayerSheet(framesDir string) error {
	ids := []LayerID{LayerWarning, LayerObjective, LayerAuxiliary, LayerCrosshair}
	sheet := NewCanvas(HUDWidth*2, HUDHeight*2)
	backgrounds := []*Canvas{
		NewCanvas(HUDWidth, HUDHeight),
		NewCanvas(HUDWidth, HUDHeight),
		NewCanvas(HUDWidth, HUDHeight),
		NewCanvas(HUDWidth, HUDHeight),
	}
	for i, bg := range backgrounds {
		drawBackground(bg)
		_ = i
	}
	for i, id := range ids {
		layer := RenderLayer(0, id, ModeColor)
		cellX := (i % 2) * HUDWidth
		cellY := (i / 2) * HUDHeight
		backgrounds[i].Composite(layer, 0, 0)
		sheet.Composite(backgrounds[i], cellX, cellY)
	}
	return SavePNG(filepath.Join(framesDir, "layer_contact_sheet_color.png"), sheet)
}

func exportManifest(path string) error {
	m := manifest{
		Canvas: [2]int{HUDWidth, HUDHeight},
		Frames: FrameCount,
		Modes:  []string{"color", "grayscale", "reduced"},
		CrosshairKeepout: keepoutManifest{
			X: CrosshairX, Y: CrosshairY, Radius: KeepoutRadius,
		},
		Contrast: map[string]float64{
			"warning":   relativeContrast(luma(colWarningHot), luma(colPanel)),
			"objective": relativeContrast(luma(colObjectHi), luma(colPanelSoft)),
			"auxiliary": relativeContrast(luma(colAux), luma(colPanel)),
			"crosshair": relativeContrast(luma(colWhite), luma(colBackground)),
		},
	}
	for _, spec := range sortedLayerSpecs() {
		m.Layers = append(m.Layers, layerManifest{
			ID:              spec.ID.String(),
			Priority:        spec.Priority,
			TypeScale:       spec.TypeScale,
			Opacity:         spec.Opacity,
			Outline:         spec.Outline,
			MotionPriority:  spec.MotionPriority,
			MotionAmplitude: spec.MotionAmplitude,
			Critical:        spec.Critical,
		})
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
