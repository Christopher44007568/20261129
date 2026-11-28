package main

import (
	"image"
	"testing"
)

func TestRenderAllFrames(t *testing.T) {
	for _, frame := range BuildFrames() {
		canvas := RenderFrame(frame, 640, 360, 1)
		if got := canvas.Img.Bounds().Dx(); got != 640 {
			t.Fatalf("%s width = %d", frame.Phase.Name(), got)
		}
		if got := canvas.Img.Bounds().Dy(); got != 360 {
			t.Fatalf("%s height = %d", frame.Phase.Name(), got)
		}
		if len(canvas.Img.Pix) == 0 {
			t.Fatalf("%s rendered empty image", frame.Phase.Name())
		}
	}
}

func TestContactSheetLayout(t *testing.T) {
	frames := BuildFrames()
	images := make([]*image.RGBA, 0, len(frames))
	for _, frame := range frames {
		images = append(images, RenderFrame(frame, 320, 180, 1).Downsample())
	}
	sheet := makeContactSheet(images, 1280, 720)
	if sheet.Bounds().Dx() <= 320 || sheet.Bounds().Dy() <= 180 {
		t.Fatalf("unexpected contact sheet size: %v", sheet.Bounds())
	}
}
