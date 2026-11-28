package vrfocus

import (
	"image"
	"math"
	"testing"
)

func TestRenderPreservesWorldGeometry(t *testing.T) {
	cfg := testConfig()
	scene := DefaultScene()
	cue := DefaultFocusCue()
	calA := Calibration{}
	calB := Calibration{
		Left:  Vec2{X: -120, Y: -40},
		Right: Vec2{X: 180, Y: 55},
	}

	a, err := Render(cfg, scene, cue, calA)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(cfg, scene, cue, calB)
	if err != nil {
		t.Fatal(err)
	}

	assertSameGeometry(t, a.Left, b.Left)
	assertSameGeometry(t, a.Right, b.Right)
	if imageEqual(a.Left.Image, b.Left.Image) {
		t.Fatal("different cue offsets should move the photometric cue")
	}
	if !b.CueWithinFusibleRange {
		t.Fatal("resolved cue is outside fusible range")
	}
	if math.Abs(b.CueResidualDisparityPx) > b.Calibration.FusionLimitPx+1e-9 {
		t.Fatalf("residual %f exceeds limit %f", b.CueResidualDisparityPx, b.Calibration.FusionLimitPx)
	}
	if math.Abs(b.Calibration.AppliedVerticalPx) > b.Calibration.VerticalLimitPx+1e-9 {
		t.Fatalf("vertical residual %f exceeds limit %f", b.Calibration.AppliedVerticalPx, b.Calibration.VerticalLimitPx)
	}
}

func TestCueStrengthDoesNotMoveGeometry(t *testing.T) {
	cfg := testConfig()
	scene := DefaultScene()
	off := FocusCue{
		AttentionRadiusDeg: 1,
		PeripheralStartDeg: 2,
		PeripheralEndDeg:   3,
		PeripheralFloor:    1,
		AttentionBoost:     0,
	}
	on := DefaultFocusCue()

	a, err := Render(cfg, scene, off, Calibration{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(cfg, scene, on, Calibration{})
	if err != nil {
		t.Fatal(err)
	}
	assertSameGeometry(t, a.Left, b.Left)
	assertSameGeometry(t, a.Right, b.Right)
	if imageEqual(a.Left.Image, b.Left.Image) {
		t.Fatal("attention cue did not change any pixels")
	}
}

func TestCueAnchorFollowsWorldProjectionAndCorrection(t *testing.T) {
	cfg := testConfig()
	scene := DefaultScene()
	cal := Calibration{
		Left:  Vec2{X: 2, Y: -1},
		Right: Vec2{X: -3, Y: 1.5},
	}
	result, err := Render(cfg, scene, DefaultFocusCue(), cal)
	if err != nil {
		t.Fatal(err)
	}

	wantLeft := result.TargetLeftPx.Add(result.Calibration.AppliedLeft)
	wantRight := result.TargetRightPx.Add(result.Calibration.AppliedRight)
	if result.Left.CueAnchor != wantLeft {
		t.Fatalf("left anchor=%#v want=%#v", result.Left.CueAnchor, wantLeft)
	}
	if result.Right.CueAnchor != wantRight {
		t.Fatalf("right anchor=%#v want=%#v", result.Right.CueAnchor, wantRight)
	}
}

func TestRenderedHeatmapReportsCueDisparity(t *testing.T) {
	cfg := testConfig()
	scene := DefaultScene()
	cue := DefaultFocusCue()
	good, err := Render(cfg, scene, cue, Calibration{})
	if err != nil {
		t.Fatal(err)
	}
	bad, err := Render(cfg, scene, cue, Calibration{
		Left:  Vec2{X: -80, Y: 0},
		Right: Vec2{X: 80, Y: 0},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := good.Comfort.Bounds().Size(); got != (image.Point{X: cfg.Width, Y: cfg.Height}) {
		t.Fatalf("comfort size=%v", got)
	}
	if bad.ComfortStats.Mean >= good.ComfortStats.Mean {
		t.Fatalf("larger cue disparity should reduce comfort: good=%f bad=%f",
			good.ComfortStats.Mean, bad.ComfortStats.Mean)
	}
	for name, stats := range map[string]ComfortStats{"good": good.ComfortStats, "bad": bad.ComfortStats} {
		if stats.Minimum < 0 || stats.Maximum > 1 || stats.Mean < 0 || stats.Mean > 1 {
			t.Fatalf("%s comfort stats out of range: %#v", name, stats)
		}
		if stats.BelowHalfPct < 0 || stats.BelowHalfPct > 100 {
			t.Fatalf("%s below-half percentage out of range: %f", name, stats.BelowHalfPct)
		}
	}
}

func TestFocusCueGainShape(t *testing.T) {
	cue := DefaultFocusCue()
	center := cue.Gain(0)
	middle := cue.Gain(7)
	edge := cue.Gain(40)
	if !(center > middle && middle > edge) {
		t.Fatalf("expected monotonically decreasing gain, got center=%f middle=%f edge=%f", center, middle, edge)
	}
	if edge < cue.PeripheralFloor*0.99 {
		t.Fatalf("edge gain %f is below floor %f", edge, cue.PeripheralFloor)
	}
	if math.Abs(cue.Gain(10)-cue.Gain(10)) > 1e-12 {
		t.Fatal("cue gain is not deterministic")
	}
}

func assertSameGeometry(t *testing.T, a, b *Frame) {
	t.Helper()
	if a.Eye != b.Eye || len(a.Depth) != len(b.Depth) {
		t.Fatal("frames are not comparable")
	}
	for i := range a.Depth {
		if a.Depth[i] != b.Depth[i] {
			t.Fatalf("depth changed at %d: %f != %f", i, a.Depth[i], b.Depth[i])
		}
		if a.World[i] != b.World[i] {
			t.Fatalf("world point changed at %d: %#v != %#v", i, a.World[i], b.World[i])
		}
	}
}

func imageEqual(a, b image.Image) bool {
	ab, bb := a.Bounds(), b.Bounds()
	if ab.Dx() != bb.Dx() || ab.Dy() != bb.Dy() {
		return false
	}
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			r1, g1, b1, a1 := a.At(x, y).RGBA()
			r2, g2, b2, a2 := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				return false
			}
		}
	}
	return true
}
