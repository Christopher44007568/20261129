package hatchlab

import (
	"math"
	"testing"
)

func testStyle() HatchStyle {
	return crossLines(0.1, 0.007)
}

func lineCenter(frame HatchFrame, line HatchLine, periodOffset float64) Vec3 {
	c, s := math.Cos(line.Angle), math.Sin(line.Angle)
	dir := frame.U.Mul(c).Add(frame.V.Mul(s))
	return dir.Mul(periodOffset)
}

func TestWorldPhaseIsCameraIndependent(t *testing.T) {
	frame := HatchFrame{U: V(0.8, 0.6, 0), V: V(-0.6, 0.8, 0), UOffset: 0.2}
	p := V(0.31, -0.72, 1.4)
	u1, v1 := frame.Coords(p)
	u2, v2 := frame.Coords(p)
	if u1 != u2 || v1 != v2 {
		t.Fatalf("world coordinates changed without changing p: (%v,%v) -> (%v,%v)", u1, v1, u2, v2)
	}
	if math.Abs(u1-p.Dot(frame.U)-frame.UOffset) > 1e-12 {
		t.Fatal("u is not derived from world space")
	}
}

func TestExtremeScaleDoesNotTurnSolidBlack(t *testing.T) {
	frame := HatchFrame{U: V(1, 0, 0), V: V(0, 1, 0)}
	line := testStyle().Lines[0]
	p := lineCenter(frame, line, 0.5)
	style := testStyle()
	for _, footprint := range []float64{1e-6, 1e-3, 1.0, 1e3, 1e6} {
		d := V(footprint, 0, 0)
		s := SampleHatch(frame, p, d, V(0, footprint, 0), style, 1)
		if s.Coverage >= style.MaxInk {
			t.Fatalf("footprint %g produced saturated coverage %g", footprint, s.Coverage)
		}
		if s.Coverage <= 0 {
			t.Fatalf("footprint %g erased all ink", footprint)
		}
	}
}

func TestBandLimitTransitionIsContinuous(t *testing.T) {
	frame := HatchFrame{U: V(1, 0, 0), V: V(0, 1, 0)}
	style := testStyle()
	p := lineCenter(frame, style.Lines[0], 0.5)
	prev := SampleHatch(frame, p, V(1e-5, 0, 0), V(0, 1e-5, 0), style, 1).Coverage
	maxJump := 0.0
	const steps = 4000
	for i := 0; i < steps; i++ {
		fp := 1e-5 * math.Pow(10, 9*float64(i)/(steps-1))
		cur := SampleHatch(frame, p, V(fp, 0, 0), V(0, fp, 0), style, 1).Coverage
		if math.Abs(cur-prev) > maxJump {
			maxJump = math.Abs(cur - prev)
		}
		if cur > style.MaxInk+1e-9 || cur < 0 {
			t.Fatalf("coverage out of range at footprint %g: %g", fp, cur)
		}
		prev = cur
	}
	if maxJump > 0.01 {
		t.Fatalf("band-limit transition jumped by %g", maxJump)
	}
}

func TestDarknessAddsLineFamilies(t *testing.T) {
	frame := HatchFrame{U: V(1, 0, 0), V: V(0, 1, 0)}
	style := testStyle()
	p := V(0.025, 0.037, 0)
	light := SampleHatch(frame, p, V(1e-4, 0, 0), V(0, 1e-4, 0), style, 0.02)
	dark := SampleHatch(frame, p, V(1e-4, 0, 0), V(0, 1e-4, 0), style, 0.95)
	if dark.Coverage <= light.Coverage {
		t.Fatalf("dark tone did not add cross-hatching: light=%g dark=%g", light.Coverage, dark.Coverage)
	}
}
