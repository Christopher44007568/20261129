package render

import (
	"image/color"
	"testing"

	"cullingdemo/internal/cull"
)

func TestCanvasClearAndText(t *testing.T) {
	canvas := New(64, 40)
	r, g, b, a := canvas.Image.At(10, 10).RGBA()
	background := unpack(Background)
	br, bg, bb, _ := background.RGBA()
	if r != br || g != bg || b != bb || a == 0 {
		t.Fatal("background not initialized correctly")
	}

	canvas.DrawText(2, 2, 1, "CULL 8", color.White)
	changed := false
	for y := 2; y < 10; y++ {
		for x := 2; x < 40; x++ {
			pr, pg, pb, _ := canvas.Image.At(x, y).RGBA()
			if pr == 0xffff && pg == 0xffff && pb == 0xffff {
				changed = true
			}
		}
	}
	if !changed {
		t.Fatal("bitmap text did not paint any pixels")
	}
}

func TestProjectorRoundTrip(t *testing.T) {
	camera := cull.DefaultCamera()
	matrix, _ := camera.ViewProjection()
	projector := NewProjector(matrix, 1600, 1000, camera.Position)

	x, y, _, ok := projector.Project(camera.Target)
	if !ok {
		t.Fatal("camera target is not projectable")
	}
	if x < 0 || x > 1600 || y < 0 || y > 1000 {
		t.Fatalf("target projected outside screen: (%.1f, %.1f)", x, y)
	}
}

func TestCohenSutherland(t *testing.T) {
	// A line crossing the right border should be shortened to the border.
	x0, y0, x1, y1, inside := cohenSutherland(800, 500, 2000, 500, 0, 0, 1599, 999)
	if !inside || x0 != 800 || y0 != 500 || x1 != 1599 || y1 != 500 {
		t.Fatalf("unexpected clip result: (%d,%d)-(%d,%d) inside=%v", x0, y0, x1, y1, inside)
	}

	// A fully external line on the same outside side must be rejected.
	if _, _, _, _, inside := cohenSutherland(2000, 0, 2100, 100, 0, 0, 1599, 999); inside {
		t.Fatal("external line was accepted")
	}
}
