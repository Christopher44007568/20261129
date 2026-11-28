package main

import (
	"math"
	"testing"
)

func testLevels() []Level {
	return []Level{
		{Name: "L0", MaxSSE: 4},
		{Name: "L1", MaxSSE: 12},
		{Name: "L2", MaxSSE: 32},
		{Name: "L3", MaxSSE: math.Inf(1)},
	}
}

// 视觉尺寸不变（SSE 恒定）时，不得反复触发切换。
func TestConstantErrorNoSwitch(t *testing.T) {
	levels := testLevels()
	sel := NewHysteresisSelector(levels, 0.15, 4.0) // 恰好落在阈值上
	for i := 0; i < 500; i++ {
		if _, changed := sel.Update(4.0); changed {
			t.Fatalf("frame %d: constant SSE triggered a switch", i)
		}
	}
}

// 误差在死区内抖动时，迟滞选级保持不动，朴素选级会来回跳。
func TestDeadbandAbsorbsJitter(t *testing.T) {
	levels := testLevels()
	sel := NewHysteresisSelector(levels, 0.15, 4.0)
	naiveSwitches, prev := 0, NaiveLevel(levels, 4.0)
	for i := 0; i < 200; i++ {
		sse := 4.0
		if i%2 == 0 {
			sse = 4.0 * 1.05 // 死区 ±15% 内
		}
		if _, changed := sel.Update(sse); changed {
			t.Fatalf("frame %d: jitter inside deadband triggered a switch", i)
		}
		if n := NaiveLevel(levels, sse); n != prev {
			naiveSwitches++
			prev = n
		}
	}
	if naiveSwitches == 0 {
		t.Fatal("expected naive selector to flap around the threshold")
	}
}

// 离开阈值区后回到原位置，最终层级必须与初始层级一致且不再变化。
func TestReturnToOriginStable(t *testing.T) {
	levels := testLevels()
	cam := Camera{ViewportH: 1080, FovY: math.Pi / 3}
	sc := Scenario{Frames: 240, BaseDist: 120, DriftAmp: 36, Jitter: 2, Periods: 2, SettleAt: 200, Seed: 7}
	frames, events, _ := Run(levels, cam, 0.5, 4.0, sc)

	first, last := frames[0], frames[len(frames)-1]
	if first.Dist != last.Dist {
		t.Fatalf("did not return to origin: %v vs %v", first.Dist, last.Dist)
	}
	if first.HystLOD != last.HystLOD {
		t.Fatalf("LOD changed after returning to origin: %d -> %d", first.HystLOD, last.HystLOD)
	}
	for _, e := range events {
		if e.Frame >= sc.SettleAt {
			t.Fatalf("switch at frame %d after settling back to origin", e.Frame)
		}
	}
}

// 迟滞选级的切换次数必须显著少于朴素选级。
func TestHysteresisReducesSwitches(t *testing.T) {
	levels := testLevels()
	cam := Camera{ViewportH: 1080, FovY: math.Pi / 3}
	baseDist := 0.5 / 4 * cam.ProjFactor()
	sc := Scenario{Frames: 240, BaseDist: baseDist, DriftAmp: baseDist * 0.18,
		Jitter: baseDist * 0.05, Periods: 3, SettleAt: 200, Seed: 42}
	_, events, naiveSwitches := Run(levels, cam, 0.5, 4.0, sc)
	if len(events) >= naiveSwitches {
		t.Fatalf("hysteresis switches %d not less than naive %d", len(events), naiveSwitches)
	}
	if naiveSwitches < 10 {
		t.Fatalf("scenario too tame: naive switched only %d times", naiveSwitches)
	}
}

// 朴素选级的边界映射正确性。
func TestNaiveLevelBoundaries(t *testing.T) {
	levels := testLevels()
	cases := []struct {
		sse  float64
		want int
	}{{1, 0}, {4, 0}, {4.01, 1}, {12, 1}, {12.01, 2}, {32, 2}, {1000, 3}}
	for _, c := range cases {
		if got := NaiveLevel(levels, c.sse); got != c.want {
			t.Errorf("NaiveLevel(%v) = %d, want %d", c.sse, got, c.want)
		}
	}
}
