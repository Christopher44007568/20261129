package main

import (
	"math"
	"testing"
)

func TestFillPreservesOriginalEventTimes(t *testing.T) {
	a := baseAnim()
	a.Samples[4].Event = "FOOTDOWN"
	a.Samples = append(a.Samples[:2], a.Samples[4:]...) // drop t=0.25, 0.375

	filled := FillMissing(a)

	// every original sample must appear unchanged: same time, pose and event
	for _, orig := range a.Samples {
		found := false
		for _, s := range filled {
			if math.Abs(s.T-orig.T) < timeEpsilon {
				if s.Angle != orig.Angle || s.X != orig.X || s.Y != orig.Y || s.Event != orig.Event {
					t.Fatalf("original sample at t=%.3f was altered: %+v -> %+v", orig.T, orig, s)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("original event time t=%.3f vanished after fill", orig.T)
		}
	}

	// fill frames land exactly on the missing grid times
	if len(filled) != len(a.Samples)+2 {
		t.Fatalf("expected %d samples after fill, got %d", len(a.Samples)+2, len(filled))
	}
	for _, want := range []float64{0.25, 0.375} {
		n := 0
		for _, s := range filled {
			if math.Abs(s.T-want) < timeEpsilon {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("expected exactly one fill frame at t=%.3f, got %d", want, n)
		}
	}

	// filled clip must have no missing frames and no duplicate times
	filledAnim := *a
	filledAnim.Samples = filled
	if m := MissingFrames(&filledAnim); len(m) != 0 {
		t.Fatalf("filled clip still missing frames: %v", m)
	}
	for i := 1; i < len(filled); i++ {
		if math.Abs(filled[i].T-filled[i-1].T) < timeEpsilon {
			t.Fatalf("fill introduced duplicate timestamp t=%.4f", filled[i].T)
		}
	}
}

func TestFillInterpolatesLinearly(t *testing.T) {
	a := &Anim{
		Name: "L", FPS: 4, Start: 0, End: 0.5, SeamTolerance: 8,
		Samples: []Sample{{T: 0, Angle: 0, Y: 0}, {T: 0.5, Angle: 100, Y: 20}},
	}
	filled := FillMissing(a)
	if len(filled) != 3 {
		t.Fatalf("expected 3 samples, got %d", len(filled))
	}
	mid := filled[1]
	if math.Abs(mid.T-0.25) > timeEpsilon {
		t.Fatalf("fill frame at wrong time: %v", mid.T)
	}
	if math.Abs(mid.Angle-50) > 1e-9 || math.Abs(mid.Y-10) > 1e-9 {
		t.Fatalf("bad interpolation: %+v", mid)
	}
	// endpoints untouched
	if filled[0].Angle != 0 || filled[2].Angle != 100 {
		t.Fatalf("endpoints altered: %+v", filled)
	}
}

func TestFillNoMissingIsIdentity(t *testing.T) {
	a := baseAnim()
	filled := FillMissing(a)
	if len(filled) != len(a.Samples) {
		t.Fatalf("no missing frames: fill must not add samples, got %d", len(filled))
	}
	for i := range a.Samples {
		if filled[i] != a.Samples[i] {
			t.Fatalf("sample %d altered: %+v -> %+v", i, a.Samples[i], filled[i])
		}
	}
}
