package timeline_test

import (
	"math"
	"testing"

	"timelinecollision/internal/demo"
	"timelinecollision/internal/timeline"
)

func TestWorldAnchorFollowsZoomWithoutCursorDrift(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	focus, ok := scene.FocusEvent()
	if !ok {
		t.Fatal("demo scene has no focus event")
	}
	views := []timeline.Viewport{
		demo.View(),
		{TimeStart: 18, TimeEnd: 62, X0: 232, X1: 1270},
		{TimeStart: 38, TimeEnd: 54, X0: 232, X1: 1270},
		{TimeStart: 44, TimeEnd: 48, X0: 400, X1: 1200},
	}
	for _, view := range views {
		layout, err := timeline.BuildLayout(scene, view, cfg, timeline.ModeAdjusted)
		if err != nil {
			t.Fatal(err)
		}
		if layout.Cursor == nil {
			t.Fatal("cursor anchor is nil")
		}
		expected := view.Project(focus.WorldTime)
		if math.Abs(layout.Cursor.X-expected) > 1e-9 {
			t.Fatalf("cursor drifted at view %+v: got %.12f want %.12f", view, layout.Cursor.X, expected)
		}
		for _, p := range layout.Placements {
			if got, want := p.Anchor.X, view.Project(p.WorldTime); math.Abs(got-want) > 1e-9 {
				t.Fatalf("event %s anchor drifted: got %.12f want %.12f", p.EventID, got, want)
			}
		}
		focusPlacement, ok := layout.Placement(focus.ID)
		if !ok {
			t.Fatal("focus placement missing")
		}
		if math.Abs(layout.Cursor.X-focusPlacement.Anchor.X) > 1e-9 {
			t.Fatalf("cursor and focus marker differ by %.12f", layout.Cursor.X-focusPlacement.Anchor.X)
		}
	}
}

func TestAdjustedFrameRemovesCollisions(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	layout := mustLayout(t, scene, cfg, timeline.ModeAdjusted)
	if layout.ConflictCount != 0 {
		t.Fatalf("adjusted frame still has %d conflicts", layout.ConflictCount)
	}
	if layout.ForecastHides == 0 {
		t.Fatal("expected at least one pre-emptive forecast hide")
	}
	assertPlacementClearance(t, layout)
}

func TestBeforeFrameExposesRawConflicts(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	layout := mustLayout(t, scene, cfg, timeline.ModeBefore)
	if layout.ConflictCount == 0 {
		t.Fatal("raw frame should expose overlapping labels or cursor occlusion")
	}
	if layout.VisibleCount != len(scene.Events) {
		t.Fatalf("raw frame should show every label: got %d want %d", layout.VisibleCount, len(scene.Events))
	}
}

func TestLowDensityKeepsEveryWorldAnchor(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	before := mustLayout(t, scene, cfg, timeline.ModeBefore)
	adjusted := mustLayout(t, scene, cfg, timeline.ModeAdjusted)
	low := mustLayout(t, scene, cfg, timeline.ModeLowDensity)
	if !(low.VisibleCount < adjusted.VisibleCount && adjusted.VisibleCount < before.VisibleCount) {
		t.Fatalf("visible labels are not progressively reduced: before=%d adjusted=%d low=%d",
			before.VisibleCount, adjusted.VisibleCount, low.VisibleCount)
	}
	if low.ConflictCount != 0 {
		t.Fatalf("low-density frame has %d conflicts", low.ConflictCount)
	}
	if len(low.Placements) != len(scene.Events) {
		t.Fatalf("anchors were dropped: got %d placements for %d events", len(low.Placements), len(scene.Events))
	}
	for _, event := range scene.Events {
		p, ok := low.Placement(event.ID)
		if !ok {
			t.Fatalf("missing anchor for %s", event.ID)
		}
		if math.Abs(p.Anchor.X-low.View.Project(event.WorldTime)) > 1e-9 {
			t.Fatalf("anchor for %s is no longer on its world-time projection", event.ID)
		}
	}
	assertPlacementClearance(t, low)
}

func TestForecastProducesPartialFadeBeforeHide(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	layout := mustLayout(t, scene, cfg, timeline.ModeAdjusted)
	if layout.FadedCount == 0 {
		t.Fatal("expected at least one partially faded label before full hide")
	}
	for _, p := range layout.Placements {
		if p.ForecastHide {
			if p.Visible || p.Alpha != 0 || p.HiddenReason != "forecast" {
				t.Fatalf("invalid forecast hide for %s: visible=%v alpha=%.3f reason=%q",
					p.EventID, p.Visible, p.Alpha, p.HiddenReason)
			}
		}
		if p.Visible && (p.Alpha < cfg.MinAlpha || p.Alpha > 1) {
			t.Fatalf("visible label %s has invalid alpha %.3f", p.EventID, p.Alpha)
		}
	}
}

func TestLegendStaysAtomicAcrossModesAndZoom(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	if cfg.Legend.Intersects(cfg.Plot) {
		t.Fatal("legend must occupy a reserved area separate from the label plot")
	}
	views := []timeline.Viewport{
		demo.View(),
		{TimeStart: 20, TimeEnd: 60, X0: 232, X1: 1270},
	}
	modes := []timeline.LayoutMode{
		timeline.ModeBefore,
		timeline.ModeAdjusted,
		timeline.ModeLowDensity,
	}
	for _, view := range views {
		for _, mode := range modes {
			layout := mustLayout(t, scene, cfg, mode, view)
			if layout.Config.Legend != cfg.Legend {
				t.Fatalf("legend moved in mode %s", mode)
			}
			for _, p := range layout.Placements {
				if !p.Visible {
					continue
				}
				if p.Box.Expand(cfg.LabelPadding).Intersects(cfg.Legend) {
					t.Fatalf("label %s intruded into the atomic legend", p.EventID)
				}
			}
		}
	}
}

func TestRenderProducesThreeDistinctFrames(t *testing.T) {
	scene := demo.Scene()
	cfg := demo.LayoutConfig()
	view := demo.View()
	modes := []timeline.LayoutMode{
		timeline.ModeBefore,
		timeline.ModeAdjusted,
		timeline.ModeLowDensity,
	}
	for i, mode := range modes {
		layout := mustLayout(t, scene, cfg, mode, view)
		img := timeline.RenderFrame(scene, layout, timeline.FrameMeta{
			Width:       800,
			Height:      500,
			Index:       i + 1,
			Total:       3,
			Kicker:      "TEST",
			Subtitle:    "ANCHORED TIMELINES",
			Footnote:    "RENDER SMOKE TEST",
			StatusLabel: mode.String(),
		})
		if got := img.Bounds().Dx(); got != 800 {
			t.Fatalf("unexpected width %d", got)
		}
		if got := img.Bounds().Dy(); got != 500 {
			t.Fatalf("unexpected height %d", got)
		}
		nonBackground := 0
		for y := 0; y < img.Bounds().Dy(); y += 7 {
			for x := 0; x < img.Bounds().Dx(); x += 7 {
				o := img.PixOffset(x, y)
				if img.Pix[o] > 20 || img.Pix[o+1] > 30 || img.Pix[o+2] > 45 {
					nonBackground++
				}
			}
		}
		if nonBackground < 500 {
			t.Fatalf("frame %s appears blank (%d changed samples)", mode, nonBackground)
		}
	}
}

func mustLayout(t *testing.T, scene timeline.Scene, cfg timeline.LayoutConfig, mode timeline.LayoutMode, views ...timeline.Viewport) timeline.Layout {
	t.Helper()
	view := demo.View()
	if len(views) > 0 {
		view = views[0]
	}
	layout, err := timeline.BuildLayout(scene, view, cfg, mode)
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func assertPlacementClearance(t *testing.T, layout timeline.Layout) {
	t.Helper()
	cfg := layout.Config
	for _, p := range layout.Placements {
		if !p.Visible {
			continue
		}
		if !cfg.Plot.ContainsRect(p.Box) {
			t.Fatalf("label %s escaped the plot: %+v", p.EventID, p.Box)
		}
		for _, laneY := range cfg.LaneYs {
			band := timeline.Rect{X: cfg.Plot.X, Y: laneY - 5, W: cfg.Plot.W, H: 10}
			if p.Box.Expand(2).Intersects(band) {
				t.Fatalf("label %s overlaps a timeline line at y=%.1f", p.EventID, laneY)
			}
		}
		if layout.Cursor != nil && p.Box.Expand(1).Intersects(layout.Cursor.Rect) {
			t.Fatalf("label %s overlaps the cursor channel", p.EventID)
		}
	}
	for i, a := range layout.Placements {
		if !a.Visible {
			continue
		}
		for j := 0; j < i; j++ {
			b := layout.Placements[j]
			if b.Visible && a.Box.Expand(cfg.LabelPadding/2).Intersects(b.Box) {
				t.Fatalf("labels %s and %s overlap", a.EventID, b.EventID)
			}
		}
	}
}
