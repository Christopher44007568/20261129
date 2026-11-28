package main

import (
	"math"
	"testing"
)

func colorDelta(a, b Color) float64 {
	return math.Max(math.Abs(a.R-b.R), math.Max(math.Abs(a.G-b.G), math.Abs(a.B-b.B)))
}

func TestLightRampHasNoThresholdJump(t *testing.T) {
	ramp := defaultRamp()
	const epsilon = 1e-9
	for _, edge := range ramp.Thresholds {
		before := ramp.Sample(edge - epsilon)
		after := ramp.Sample(edge + epsilon)
		if delta := colorDelta(before, after); delta > 1e-5 {
			t.Fatalf("threshold %.3f jumps by %.8f", edge, delta)
		}
	}

	if delta := colorDelta(ramp.Sample(0.05), ramp.Sample(0.95)); delta < 0.5 {
		t.Fatalf("ramp does not preserve separate shadow/highlight bands: delta %.3f", delta)
	}
}

func TestRimOnlyAddsLight(t *testing.T) {
	scene := buildCharacterScene(false)
	camera := newCamera(0.37, 0.025, 8.4, 36, 320, 384)
	scene.Lights = rotateLightingY(scene.Lights, 0.37)
	rimSeen := false

	for y := -8; y <= 8; y++ {
		for x := -8; x <= 8; x++ {
			u := float64(x) / 9
			v := float64(y) / 10
			dir := camera.Ray(u, v)
			hit, ok := intersectScene(scene.Shapes, camera.Position, dir)
			if !ok {
				continue
			}
			off := shadeSurface(hit.Point, hit.Normal, hit.Material, camera.Position, scene.Lights, false)
			on := shadeSurface(hit.Point, hit.Normal, hit.Material, camera.Position, scene.Lights, true)
			if delta := colorDelta(off.Base, on.Base); delta > 1e-12 {
				t.Fatalf("rim toggle changed base color by %.12f at (%d,%d)", delta, x, y)
			}
			if colorDelta(off.Final, off.Base) > 1e-12 {
				t.Fatalf("disabled rim still leaked into final color at (%d,%d)", x, y)
			}
			if colorDelta(on.Rim, Color{}) > 1e-5 {
				rimSeen = true
			}
		}
	}
	if !rimSeen {
		t.Fatal("expected at least one lit contour sample")
	}
}

func TestTinyCameraStepDoesNotFlash(t *testing.T) {
	opts := defaultRenderOptions()
	opts.Width = 180
	opts.Height = 220
	opts.Samples = 2
	opts.CameraYaw = 22 * math.Pi / 180
	opts.Background = false

	scene := buildCharacterScene(false)
	first := renderScene(scene, opts)
	opts.CameraYaw += (0.01 * math.Pi) / 180
	second := renderScene(scene, opts)

	var maxDiff, sumDiff, largeCount float64
	for i := 0; i < len(first.Pix); i += 4 {
		for channel := 0; channel < 3; channel++ {
			diff := math.Abs(float64(first.Pix[i+channel]) - float64(second.Pix[i+channel]))
			maxDiff = math.Max(maxDiff, diff)
			sumDiff += diff
			if diff > 16 {
				largeCount++
			}
		}
	}
	totalChannels := float64(len(first.Pix) / 4 * 3)
	meanDiff := sumDiff / totalChannels
	t.Logf("tiny camera step: max=%.2f mean=%.4f large=%.0f (%.4f%%)", maxDiff, meanDiff, largeCount, 100*largeCount/totalChannels)
	if largeCount/totalChannels > 0.0005 {
		t.Fatalf("large frame delta covers too many channels: %.0f", largeCount)
	}
	if meanDiff > 0.5 {
		t.Fatalf("mean frame delta too high: %.3f", meanDiff)
	}
}

func TestToneScanNearEveryThresholdIsContinuous(t *testing.T) {
	ramp := defaultRamp()
	const step = 5e-5
	for _, edge := range ramp.Thresholds {
		previous := ramp.Sample(edge - 0.03)
		for x := edge - 0.03 + step; x <= edge+0.03; x += step {
			current := ramp.Sample(x)
			if delta := colorDelta(previous, current); delta > 0.0015 {
				t.Fatalf("flicker-sized step %.7f near threshold %.3f", delta, edge)
			}
			previous = current
		}
	}
}
