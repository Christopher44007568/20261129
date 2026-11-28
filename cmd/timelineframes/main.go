package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"timelinecollision/internal/demo"
	"timelinecollision/internal/timeline"
)

type frameReport struct {
	File          string `json:"file"`
	Mode          string `json:"mode"`
	Visible       int    `json:"visible"`
	Hidden        int    `json:"hidden"`
	Faded         int    `json:"faded"`
	Conflicts     int    `json:"conflicts"`
	ForecastHides int    `json:"forecast_hides"`
	NoSpaceHides  int    `json:"no_space_hides"`
}

type anchorCheck struct {
	View            string  `json:"view"`
	TimeStart       float64 `json:"time_start"`
	TimeEnd         float64 `json:"time_end"`
	ZoomPxPerMinute float64 `json:"zoom_px_per_minute"`
	CursorX         float64 `json:"cursor_x"`
	EventAnchorX    float64 `json:"event_anchor_x"`
	ProjectedX      float64 `json:"projected_x"`
	DeltaPx         float64 `json:"delta_px"`
	MarkerDeltaPx   float64 `json:"marker_delta_px"`
	CursorLocked    bool    `json:"cursor_locked"`
}

type legendReport struct {
	Bounds      timeline.Rect `json:"bounds"`
	Identical   bool          `json:"identical_across_frames"`
	LabelsClear bool          `json:"labels_clear_of_legend"`
}

type report struct {
	FocusEventID   string        `json:"focus_event_id"`
	FocusWorldTime float64       `json:"focus_world_time"`
	Frames         []frameReport `json:"frames"`
	AnchorChecks   []anchorCheck `json:"anchor_checks"`
	Legend         legendReport  `json:"legend"`
	NoGraphicsSDK  bool          `json:"no_graphics_sdk"`
}

func main() {
	outDir := flag.String("out", "artifacts", "directory for PNG frames and report")
	flag.Parse()

	scene := demo.Scene()
	view := demo.View()
	cfg := demo.LayoutConfig()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	frames := []struct {
		file   string
		mode   timeline.LayoutMode
		index  int
		kicker string
		sub    string
		foot   string
		status string
	}{
		{
			file: "01-conflict-before.png", mode: timeline.ModeBefore, index: 1,
			kicker: "TEMPORAL SYSTEMS / RAW PLACEMENT",
			sub:    "A CROWDED WORLD VIEW BEFORE COLLISION AVOIDANCE",
			foot:   "RED MARKS OVERLAPPING LABELS OR CURSOR OCCLUSION / ALL 17 WORLD ANCHORS PRESENT",
			status: "CONFLICT BEFORE",
		},
		{
			file: "02-auto-adjusted.png", mode: timeline.ModeAdjusted, index: 2,
			kicker: "TEMPORAL SYSTEMS / AUTO ADJUST",
			sub:    "FORECAST FADE + CANDIDATE SEARCH + WORLD-ANCHORED LEADERS",
			foot:   "LABELS KEEP CLEARANCE FROM LINES AND THE CURSOR / THE LEGEND REMAINS ONE ATOMIC BLOCK",
			status: "AUTO ADJUSTED",
		},
		{
			file: "03-low-density.png", mode: timeline.ModeLowDensity, index: 3,
			kicker: "TEMPORAL SYSTEMS / LOW DENSITY",
			sub:    "ONLY THE STRONGEST LABELS SURVIVE; EVERY EVENT STAYS ANCHORED",
			foot:   "A WIDER FORECAST WINDOW HIDES LOW-PRIORITY LABELS BEFORE THEY CAN TOUCH",
			status: "LOW DENSITY",
		},
	}

	result := report{
		NoGraphicsSDK: true,
		Frames:        make([]frameReport, 0, len(frames)),
	}
	if focus, ok := scene.FocusEvent(); ok {
		result.FocusEventID = focus.ID
		result.FocusWorldTime = focus.WorldTime
	}

	var lay []timeline.Layout
	for _, f := range frames {
		layout, err := timeline.BuildLayout(scene, view, cfg, f.mode)
		if err != nil {
			log.Fatal(err)
		}
		lay = append(lay, layout)
		img := timeline.RenderFrame(scene, layout, timeline.FrameMeta{
			Width:       demo.CanvasWidth,
			Height:      demo.CanvasHeight,
			Index:       f.index,
			Total:       len(frames),
			Kicker:      f.kicker,
			Subtitle:    f.sub,
			Footnote:    f.foot,
			StatusLabel: f.status,
		})
		path := filepath.Join(*outDir, f.file)
		if err := savePNG(path, img); err != nil {
			log.Fatal(err)
		}
		result.Frames = append(result.Frames, frameReport{
			File:          path,
			Mode:          f.mode.String(),
			Visible:       layout.VisibleCount,
			Hidden:        layout.HiddenCount,
			Faded:         layout.FadedCount,
			Conflicts:     layout.ConflictCount,
			ForecastHides: layout.ForecastHides,
			NoSpaceHides:  layout.NoSpaceHides,
		})
		fmt.Printf("wrote %s (%d visible, %d hidden, %d conflicts)\n",
			path, layout.VisibleCount, layout.HiddenCount, layout.ConflictCount)
	}

	result.AnchorChecks = anchorChecks(scene, cfg)
	result.Legend = checkLegend(lay)
	if err := writeJSON(filepath.Join(*outDir, "layout-report.json"), result); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", filepath.Join(*outDir, "layout-report.json"))
}

func anchorChecks(scene timeline.Scene, cfg timeline.LayoutConfig) []anchorCheck {
	focus, ok := scene.FocusEvent()
	if !ok {
		return nil
	}
	views := []struct {
		name string
		v    timeline.Viewport
	}{
		{"base", demo.View()},
		{"zoom-1.5x", timeline.Viewport{TimeStart: 18, TimeEnd: 62, X0: 232, X1: 1270}},
		{"zoom-3x", timeline.Viewport{TimeStart: 38, TimeEnd: 54, X0: 232, X1: 1270}},
	}
	out := make([]anchorCheck, 0, len(views))
	for _, entry := range views {
		layout, err := timeline.BuildLayout(scene, entry.v, cfg, timeline.ModeAdjusted)
		if err != nil {
			log.Fatal(err)
		}
		projected := entry.v.Project(focus.WorldTime)
		cursorX := math.NaN()
		if layout.Cursor != nil {
			cursorX = layout.Cursor.X
		}
		anchorX, markerDelta := math.NaN(), math.NaN()
		if p, ok := layout.Placement(focus.ID); ok {
			anchorX = p.Anchor.X
			markerDelta = math.Abs(anchorX - cursorX)
		}
		delta := math.Abs(cursorX - projected)
		out = append(out, anchorCheck{
			View:            entry.name,
			TimeStart:       entry.v.TimeStart,
			TimeEnd:         entry.v.TimeEnd,
			ZoomPxPerMinute: entry.v.Zoom(),
			CursorX:         cursorX,
			EventAnchorX:    anchorX,
			ProjectedX:      projected,
			DeltaPx:         delta,
			MarkerDeltaPx:   markerDelta,
			CursorLocked:    delta < 1e-9 && markerDelta < 1e-9,
		})
	}
	return out
}

func checkLegend(layouts []timeline.Layout) legendReport {
	if len(layouts) == 0 {
		return legendReport{}
	}
	bounds := layouts[0].Config.Legend
	identical := true
	clear := true
	for _, layout := range layouts {
		if layout.Config.Legend != bounds {
			identical = false
		}
		for _, p := range layout.Placements {
			if p.Visible && p.Box.Expand(layout.Config.LabelPadding).Intersects(bounds) {
				clear = false
			}
		}
	}
	return legendReport{Bounds: bounds, Identical: identical, LabelsClear: clear}
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
