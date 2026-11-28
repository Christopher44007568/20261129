package main

import (
	"image"
	"math"
	"testing"
)

func closeVec(a, b Vec2) bool {
	return math.Abs(a.X-b.X) < 1e-6 && math.Abs(a.Y-b.Y) < 1e-6
}

func TestFourCornerHomographyRoundTrip(t *testing.T) {
	src := [4]Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	dst := [4]Vec2{{82, 51}, {349, 73}, {328, 286}, {96, 311}}
	h, ok := Homography(src, dst)
	if !ok {
		t.Fatal("Homography rejected a valid quad")
	}
	inv, ok := invert3(h)
	if !ok {
		t.Fatal("inverse homography is singular")
	}
	for i := range src {
		got, valid := MapHomography(h, src[i])
		if !valid || !closeVec(got, dst[i]) {
			t.Fatalf("forward corner %d: got %+v, want %+v", i, got, dst[i])
		}
		back, valid := MapHomography(inv, dst[i])
		if !valid || !closeVec(back, src[i]) {
			t.Fatalf("inverse corner %d: got %+v, want %+v", i, back, src[i])
		}
	}
}

func TestInverseHomographyRejectsOutsideScreen(t *testing.T) {
	src := [4]Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	dst := [4]Vec2{{100, 60}, {330, 82}, {314, 270}, {114, 294}}
	h, ok := Homography(src, dst)
	if !ok {
		t.Fatal("Homography failed")
	}
	inv, _ := invert3(h)
	for _, p := range []Vec2{{70, 160}, {360, 160}, {210, 30}, {210, 330}} {
		uv, valid := MapHomography(inv, p)
		if !valid {
			t.Fatal("unexpected singular mapping")
		}
		if uv.X >= 0 && uv.X <= 1 && uv.Y >= 0 && uv.Y <= 1 {
			t.Fatalf("outside point %+v mapped inside texture at %+v", p, uv)
		}
	}
}

func TestFrameAtUsesFloorAndClamps(t *testing.T) {
	clip := &Clip{W: 4, H: 4, FPS: 24, FrameCount: 20}
	cases := []struct {
		seconds float64
		want    int
	}{
		{-1, 0},
		{0, 0},
		{0.5 / 24, 0},
		{1.0 / 24, 1},
		{9.99 / 24, 9},
		{10.0 / 24, 10},
		{10, 19},
	}
	for _, tc := range cases {
		if got := clip.FrameAt(tc.seconds); got != tc.want {
			t.Errorf("FrameAt(%g) = %d, want %d", tc.seconds, got, tc.want)
		}
	}
}

func TestPauseFreezesTextureAndGeometry(t *testing.T) {
	clip := NewSyntheticClip()
	playback := NewPlayback(clip)
	playback.SeekFrame(9)
	frozen := playback.Pause(PauseCamera(), ScreenAtFrame(9))
	if frozen.Frame != 9 || !frozen.Paused {
		t.Fatalf("unexpected frozen shot: frame=%d paused=%v", frozen.Frame, frozen.Paused)
	}
	if frozen.Texture != clip.Frame(9) {
		t.Fatal("paused frame did not use the cached frame-9 texture")
	}

	// Advance the clock and perform a fast camera cut toward another frame's
	// pose. Resolve must still return the exact frozen frame and geometry.
	playback.Advance(1.0)
	cut := playback.Resolve(ObliqueCamera(), ScreenAtFrame(15))
	if cut != frozen {
		t.Fatalf("camera cut changed frozen state:\n got %+v\nwant %+v", cut, frozen)
	}
	if cut.Texture == clip.Frame(10) {
		t.Fatal("paused texture leaked the next frame")
	}

	renderer := NewRenderer(160, 112, 1)
	before := renderer.Render(RenderSpec{Shot: frozen, Title: "PAUSED"})
	after := renderer.Render(RenderSpec{Shot: cut, Title: "PAUSED"})
	if !samePixels(before, after) {
		t.Fatal("paused render changed after camera cut")
	}
}

func TestRenderSizeAndEdgeClipping(t *testing.T) {
	clip := NewSyntheticClip()
	playback := NewPlayback(clip)
	playback.SeekFrame(4)
	shot := playback.Resolve(FrontCamera(), ScreenAtFrame(4))
	renderer := NewRenderer(140, 100, 1)
	img := renderer.Render(RenderSpec{Shot: shot, Title: "FRONT"})
	if got := img.Bounds().Size(); got != (image.Point{X: 140, Y: 100}) {
		t.Fatalf("unexpected render size: %v", got)
	}

	projector := NewProjector(shot.Camera, 140, 100)
	quad, ok := projectedCorners(shot, projector)
	if !ok {
		t.Fatal("screen projected behind camera")
	}
	for _, p := range []Vec2{{2, 2}, {137, 2}, {2, 97}, {137, 97}} {
		if pointInConvexQuad(quad, p) {
			t.Fatalf("viewport corner %+v unexpectedly lies inside the screen quad", p)
		}
	}
}
