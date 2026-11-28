package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestHierarchyUsesSizeOpacityOutlineAndMotion(t *testing.T) {
	warning := specFor(LayerWarning)
	objective := specFor(LayerObjective)
	aux := specFor(LayerAuxiliary)
	crosshair := specFor(LayerCrosshair)

	if !(warning.TypeScale > objective.TypeScale && objective.TypeScale > aux.TypeScale) {
		t.Fatalf("type scale does not form a hierarchy: %d/%d/%d",
			warning.TypeScale, objective.TypeScale, aux.TypeScale)
	}
	if !(warning.Opacity >= objective.Opacity && objective.Opacity > aux.Opacity) {
		t.Fatalf("opacity does not form a hierarchy: %.2f/%.2f/%.2f",
			warning.Opacity, objective.Opacity, aux.Opacity)
	}
	if !(warning.Outline > objective.Outline && objective.Outline > aux.Outline) {
		t.Fatalf("outline weight does not form a hierarchy: %d/%d/%d",
			warning.Outline, objective.Outline, aux.Outline)
	}
	if !(warning.MotionPriority > objective.MotionPriority &&
		objective.MotionPriority > aux.MotionPriority &&
		aux.MotionPriority > crosshair.MotionPriority) {
		t.Fatal("motion priority does not follow visual priority")
	}
	if !(crosshair.Priority > warning.Priority &&
		warning.Priority > objective.Priority &&
		objective.Priority > aux.Priority) {
		t.Fatal("layer priority ordering is inconsistent")
	}
	if !warning.Critical || !objective.Critical || !crosshair.Critical {
		t.Fatal("warning, objective and crosshair must remain critical")
	}
}

func TestSecondaryLayersStayOutsideCrosshairKeepout(t *testing.T) {
	secondary := []LayerID{LayerWarning, LayerObjective, LayerAuxiliary}
	for frameIndex := 0; frameIndex < FrameCount; frameIndex++ {
		frame := frameAt(frameIndex)
		for _, id := range secondary {
			if layerBounds(id, frame).IntersectsCircle(CrosshairX, CrosshairY, KeepoutRadius) {
				t.Fatalf("%s bounds enter the crosshair keep-out on frame %d", id, frameIndex)
			}
		}

		layers := RenderLayers(frame)
		for _, id := range secondary {
			layer := layers[id]
			for y := int(CrosshairY - KeepoutRadius); y <= int(CrosshairY+KeepoutRadius); y++ {
				for x := int(CrosshairX - KeepoutRadius); x <= int(CrosshairX+KeepoutRadius); x++ {
					if math.Hypot(float64(x)+0.5-CrosshairX, float64(y)+0.5-CrosshairY) >= KeepoutRadius {
						continue
					}
					if layer.At(x, y).A > 0.005 {
						t.Fatalf("%s paints inside the crosshair keep-out on frame %d at %d,%d", id, frameIndex, x, y)
					}
				}
			}
		}
	}
}

func TestGrayscaleAndReducedModesPreserveLuminance(t *testing.T) {
	color := RenderFrame(3, ModeColor)
	gray := RenderFrame(3, ModeGrayscale)
	reduced := RenderFrame(3, ModeReduced)

	for i := range color.Pix {
		want := luma(color.Pix[i])
		if got := luma(gray.Pix[i]); math.Abs(got-want) > 1e-9 {
			t.Fatalf("grayscale luminance changed at pixel %d: %.9f -> %.9f", i, want, got)
		}
		if got := luma(reduced.Pix[i]); math.Abs(got-want) > 1e-9 {
			t.Fatalf("reduced-saturation luminance changed at pixel %d: %.9f -> %.9f", i, want, got)
		}
		if gray.Pix[i].R != gray.Pix[i].G || gray.Pix[i].G != gray.Pix[i].B {
			t.Fatalf("grayscale frame contains chromatic pixel %d", i)
		}
	}
}

func TestCriticalTextSurvivesLowSaturation(t *testing.T) {
	regions := map[string]Rect{
		"warning title":    {X: 85, Y: 218, W: 132, H: 51},
		"warning action":   {X: 85, Y: 291, W: 168, H: 17},
		"objective title":  {X: 420, Y: 40, W: 120, H: 17},
		"objective target": {X: 398, Y: 67, W: 164, H: 17},
	}
	for _, mode := range []Mode{ModeGrayscale, ModeReduced} {
		frame := RenderFrame(0, mode)
		for name, region := range regions {
			dark, bright, brightPixels := lumaRange(frame, region)
			contrast := relativeContrast(bright, dark)
			if contrast < 4.5 || brightPixels < 40 {
				t.Fatalf("%s in %s mode is not legible: contrast %.2f, bright pixels %d",
					name, mode, contrast, brightPixels)
			}
		}
	}
}

func TestModesProduceOpaqueFrames(t *testing.T) {
	for _, mode := range []Mode{ModeColor, ModeGrayscale, ModeReduced} {
		frame := RenderFrame(0, mode)
		for i, p := range frame.Pix {
			if p.A < 0.999 {
				t.Fatalf("%s frame pixel %d is not opaque: %.3f", mode, i, p.A)
			}
		}
	}
}

func TestExportAllWritesReviewAssets(t *testing.T) {
	dir := t.TempDir()
	if err := ExportAll(dir); err != nil {
		t.Fatal(err)
	}
	required := []string{
		"hud_color.png",
		"hud_grayscale.png",
		"hud_reduced.png",
		"hud_metrics.json",
		"frames/color_contact_sheet.png",
		"frames/grayscale_contact_sheet.png",
		"frames/reduced_contact_sheet.png",
		"frames/layer_warning_color.png",
		"frames/layer_objective_grayscale.png",
		"frames/layer_auxiliary_reduced.png",
		"frames/layer_crosshair_grayscale.png",
	}
	for _, name := range required {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("missing output %s: %v", name, err)
		}
		if info.Size() == 0 {
			t.Fatalf("empty output %s", name)
		}
	}
}

func lumaRange(c *Canvas, r Rect) (dark, bright float64, brightPixels int) {
	dark = 1
	x0 := maxInt(0, int(r.X))
	y0 := maxInt(0, int(r.Y))
	x1 := minInt(c.W, int(r.Right()))
	y1 := minInt(c.H, int(r.Bottom()))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			v := luma(c.At(x, y))
			dark = math.Min(dark, v)
			bright = math.Max(bright, v)
			if v > 0.45 {
				brightPixels++
			}
		}
	}
	return dark, bright, brightPixels
}
