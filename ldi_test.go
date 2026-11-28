package ldi

import (
	"image/color"
	"testing"
)

func TestCameraProjectionRoundTrip(t *testing.T) {
	cam := NewCamera(160, 120, 140)
	cam.Position = Vec3{X: 7, Y: -3, Z: 5}
	cam.Yaw = 0.21
	cam.Pitch = -0.13
	want := Vec3{X: 2, Y: 4, Z: 31}

	pc := cam.WorldToCamera(want)
	got := cam.CameraToWorld(pc)
	if (got.Sub(want)).Length() > 1e-9 {
		t.Fatalf("camera round trip = %#v, want %#v", got, want)
	}

	u, v, depth, ok := cam.Project(want)
	if !ok {
		t.Fatal("expected point in front of camera")
	}
	origin, dir := cam.Ray(u, v)
	cameraDepth := cam.WorldToCamera(origin.Add(dir)).Sub(cam.WorldToCamera(origin)).Z
	reconstructed := origin.Add(dir.Scale(depth / cameraDepth))
	if (reconstructed.Sub(want)).Length() > 1e-9 {
		t.Fatalf("ray round trip = %#v, want %#v", reconstructed, want)
	}
	if got := cam.Unproject(u, v, depth); (got.Sub(want)).Length() > 1e-9 {
		t.Fatalf("unproject = %#v, want %#v", got, want)
	}
}

func TestAddLayerKeepsFrontToBackOrder(t *testing.T) {
	l := NewLDI(1, 1)
	l.AddLayer(0, 0, Layer{Color: color.RGBA{R: 9, A: 255}, Depth: 30, SourceLayer: 2})
	l.AddLayer(0, 0, Layer{Color: color.RGBA{G: 9, A: 255}, Depth: 10, SourceLayer: 1})

	if got := l.Pixels[0][0].Color.G; got != 9 {
		t.Fatalf("front red channel = %d, want nearest layer", got)
	}
	if got := l.Pixels[0][1].Depth; got != 30 {
		t.Fatalf("back depth = %v, want 30", got)
	}
}

func TestDemoLDIContainsSortedHiddenLayers(t *testing.T) {
	cam := NewCamera(96, 72, 78)
	l := BuildDemoLDI(cam)
	if !l.Valid() {
		t.Fatal("demo LDI is not valid")
	}
	layers := l.At(48, 36)
	if len(layers) < 2 {
		t.Fatalf("center has %d layers, want foreground plus background", len(layers))
	}
	for i, layer := range layers {
		if layer.SourceLayer != i {
			t.Fatalf("layer %d source index = %d", i, layer.SourceLayer)
		}
		if i > 0 && layers[i-1].Depth >= layer.Depth {
			t.Fatalf("layers are not front-to-back at %d: %v >= %v", i, layers[i-1].Depth, layer.Depth)
		}
	}
}
