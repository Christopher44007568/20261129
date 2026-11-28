package main

import "testing"

func TestLinesStartOutsideSubjectAndAvoidFace(t *testing.T) {
	frames := BuildFrames()
	var dash Frame
	for _, frame := range frames {
		if frame.Phase == PhaseDash {
			dash = frame
		}
	}
	if len(dash.Lines) < 40 {
		t.Fatalf("expected dense dash lines, got %d", len(dash.Lines))
	}
	tail := dash.Motion.Direction().Mul(-1)
	for i, line := range dash.Lines {
		start := line.Points[0]
		if !dash.Figure.Mask.Clear(start, 0) {
			t.Fatalf("line %d starts inside subject at %+v", i, start)
		}
		end := line.Points[len(line.Points)-1]
		if end.Sub(start).Dot(tail) <= 0 {
			t.Fatalf("line %d is not trailing the motion vector", i)
		}
		for j := 1; j < len(line.Points); j++ {
			if !dash.Figure.Mask.ClearSegment(line.Points[j-1], line.Points[j], line.Widths[j]*0.5) {
				t.Fatalf("line %d crosses the subject", i)
			}
			if !dash.Figure.Mask.FaceClearSegment(line.Points[j-1], line.Points[j], line.Widths[j]*0.5) {
				t.Fatalf("line %d crosses the protected face", i)
			}
		}
	}
}

func TestLineCountTracksMotionEnergy(t *testing.T) {
	var charge, dash, stop Frame
	for _, frame := range BuildFrames() {
		switch frame.Phase {
		case PhaseCharge:
			charge = frame
		case PhaseDash:
			dash = frame
		case PhaseStop:
			stop = frame
		}
	}
	if len(charge.Lines) == 0 || len(charge.Lines) >= len(dash.Lines) {
		t.Fatalf("charge/dash line counts are not ordered: %d / %d",
			len(charge.Lines), len(dash.Lines))
	}
	if len(stop.Lines) != 0 || stop.Motion.Visible() {
		t.Fatalf("stop frame must have faded lines, got %d at effect %.4f",
			len(stop.Lines), stop.Motion.Effect)
	}
}

func TestStillMotionGeneratesNoLines(t *testing.T) {
	fig := MakeFigure(PhaseStop)
	m := MotionField{LastDir: Vec2{X: 1}}
	lines := GenerateSpeedLines(fig.Mask, m, LineConfig{Center: fig.Hip, MaxRadius: 760})
	if len(lines) != 0 {
		t.Fatalf("still frame generated %d lines", len(lines))
	}
}
