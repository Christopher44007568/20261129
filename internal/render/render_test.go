package render

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"trailchart/internal/trail"
)

func TestSubjectNotOccludedByTrail(t *testing.T) {
	style := DefaultStyle()
	canvas := NewCanvas(120, 80, style.Background)

	samples := []trail.Sample{
		{Pos: trail.Point{X: 20, Y: 40}, Strength: 1},
		{Pos: trail.Point{X: 40, Y: 40}, Strength: 1},
		{Pos: trail.Point{X: 60, Y: 40}, Strength: 1},
	}
	subject := trail.Point{X: 60, Y: 40}
	canvas.DrawTrail(samples, style)
	canvas.DrawSubject(subject, style)

	i := canvas.Image().PixOffset(int(subject.X), int(subject.Y))
	pix := canvas.Image().Pix
	if pix[i] != style.Subject.R || pix[i+1] != style.Subject.G || pix[i+2] != style.Subject.B {
		t.Fatalf("subject center pixel = {%d %d %d}, want subject color {%d %d %d}",
			pix[i], pix[i+1], pix[i+2], style.Subject.R, style.Subject.G, style.Subject.B)
	}
	if pix[i+3] != 255 {
		t.Fatalf("subject center alpha = %d, want 255", pix[i+3])
	}
}

func TestDisabledTrailLeavesBackgroundUntouched(t *testing.T) {
	style := DefaultStyle()
	canvas := NewCanvas(80, 60, style.Background)
	canvas.DrawTrail(nil, style)
	canvas.DrawSubject(trail.Point{X: 40, Y: 30}, style)

	// A corner far from the subject must remain exactly the background color.
	i := canvas.Image().PixOffset(2, 2)
	pix := canvas.Image().Pix
	if pix[i] != style.Background.R || pix[i+1] != style.Background.G ||
		pix[i+2] != style.Background.B || pix[i+3] != style.Background.A {
		t.Fatalf("background pixel = {%d %d %d %d}, want background color",
			pix[i], pix[i+1], pix[i+2], pix[i+3])
	}
}

func TestSavePNGRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "frame.png")
	canvas := NewCanvas(40, 30, DefaultStyle().Background)
	if err := SavePNG(path, canvas.Image()); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if img.Bounds().Dx() != 40 || img.Bounds().Dy() != 30 {
		t.Fatalf("decoded size = %v, want 40x30", img.Bounds())
	}
}
