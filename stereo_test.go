package vrfocus

import (
	"math"
	"testing"
)

func testConfig() Config {
	return Config{
		Width:                   160,
		Height:                  90,
		FocalPx:                 200,
		IPD:                     0.064,
		MaxFusibleDisparityDeg:  1,
		MaxVerticalDisparityDeg: 0.3,
	}
}

func TestProjectionUsesFixedEyeOrigins(t *testing.T) {
	cfg := testConfig()
	point := Vec3{X: 0.08, Y: -0.02, Z: 1.6}

	left, err := cfg.Project(Left, point)
	if err != nil {
		t.Fatal(err)
	}
	right, err := cfg.Project(Right, point)
	if err != nil {
		t.Fatal(err)
	}
	if left.X <= right.X {
		t.Fatalf("expected crossed disparity, left=%f right=%f", left.X, right.X)
	}
	disparity, err := cfg.HorizontalDisparityPx(point)
	if err != nil {
		t.Fatal(err)
	}
	want := -cfg.FocalPx * cfg.IPD / point.Z
	if math.Abs(disparity-want) > 1e-9 {
		t.Fatalf("disparity=%f want=%f", disparity, want)
	}
}

func TestCalibrationClampsOnlyDifferentialDisparity(t *testing.T) {
	cfg := testConfig()
	cal := Calibration{
		Left:  Vec2{X: -4, Y: 1},
		Right: Vec2{X: 106, Y: 21},
	}
	got, err := cfg.ResolveCalibration(cal)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Clamped {
		t.Fatal("expected calibration to be clamped")
	}
	if math.Abs(got.AppliedResidualPx) > got.FusionLimitPx+1e-9 {
		t.Fatalf("horizontal residual %f exceeds limit %f", got.AppliedResidualPx, got.FusionLimitPx)
	}
	if math.Abs(got.AppliedVerticalPx) > got.VerticalLimitPx+1e-9 {
		t.Fatalf("vertical residual %f exceeds limit %f", got.AppliedVerticalPx, got.VerticalLimitPx)
	}
	actualX := got.AppliedRight.X - got.AppliedLeft.X
	if math.Abs(actualX-got.AppliedResidualPx) > 1e-9 {
		t.Fatalf("reported horizontal residual %f, applied %f", got.AppliedResidualPx, actualX)
	}
	actualY := got.AppliedRight.Y - got.AppliedLeft.Y
	if math.Abs(actualY-got.AppliedVerticalPx) > 1e-9 {
		t.Fatalf("reported vertical residual %f, applied %f", got.AppliedVerticalPx, actualY)
	}

	meanBefore := (cal.Left.X + cal.Right.X) / 2
	meanAfter := (got.AppliedLeft.X + got.AppliedRight.X) / 2
	if math.Abs(meanBefore-meanAfter) > 1e-9 {
		t.Fatalf("common alignment offset changed: before=%f after=%f", meanBefore, meanAfter)
	}
}

func TestCalibrationKeepsFusibleOffsetsExact(t *testing.T) {
	cfg := testConfig()
	cal := Calibration{
		Left:  Vec2{X: 2.2, Y: -0.35},
		Right: Vec2{X: -1.1, Y: 0.20},
	}
	got, err := cfg.ResolveCalibration(cal)
	if err != nil {
		t.Fatal(err)
	}
	if got.Clamped {
		t.Fatal("small calibration should not be clamped")
	}
	if got.AppliedLeft != cal.Left || got.AppliedRight != cal.Right {
		t.Fatalf("small calibration changed: %#v %#v", got.AppliedLeft, got.AppliedRight)
	}
}

func TestPixelDisparityRoundTrip(t *testing.T) {
	cfg := testConfig()
	limit := cfg.MaxFusibleDisparityPx()
	degrees := PixelOffsetToDegrees(limit, cfg.FocalPx)
	if math.Abs(degrees-cfg.MaxFusibleDisparityDeg) > 1e-9 {
		t.Fatalf("degrees=%f want=%f", degrees, cfg.MaxFusibleDisparityDeg)
	}
}
