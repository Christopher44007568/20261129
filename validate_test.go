package main

import (
	"math"
	"testing"
)

func baseAnim() *Anim {
	s := []Sample{}
	for k := 0; k <= 8; k++ {
		u := float64(k) / 8
		s = append(s, Sample{T: u, Angle: 40 * (1 - 2*u)})
	}
	// close the loop so the seam is clean by default
	s[8].Angle = s[0].Angle
	return &Anim{Name: "T", FPS: 8, Start: 0, End: 1, Loop: true, SeamTolerance: 8, Samples: s}
}

func hasFatal(rep *Report, code string) bool {
	for _, is := range rep.Issues {
		if is.Fatal && is.Code == code {
			return true
		}
	}
	return false
}

func TestCleanLoopPasses(t *testing.T) {
	rep := Check(baseAnim())
	if !rep.OK() {
		t.Fatalf("expected clean pass, got %+v", rep.Issues)
	}
	if len(rep.Missing) != 0 {
		t.Fatalf("expected no missing frames, got %v", rep.Missing)
	}
}

func TestDuplicateTimestampRejected(t *testing.T) {
	a := baseAnim()
	dup := a.Samples[2]
	a.Samples = append(a.Samples, dup)
	// keep sorted by T
	for i := len(a.Samples) - 1; i > 0 && a.Samples[i].T < a.Samples[i-1].T; i-- {
		a.Samples[i], a.Samples[i-1] = a.Samples[i-1], a.Samples[i]
	}
	rep := Check(a)
	if !hasFatal(rep, "DUPLICATE_TIME") {
		t.Fatalf("duplicate timestamp must be rejected, got %+v", rep.Issues)
	}
	if rep.OK() {
		t.Fatal("report must not be OK with duplicates")
	}
}

func TestOutOfRangeRejected(t *testing.T) {
	a := baseAnim()
	a.Samples = append(a.Samples, Sample{T: 1.5, Angle: 0})
	rep := Check(a)
	if !hasFatal(rep, "OUT_OF_RANGE") {
		t.Fatalf("sample beyond declared range must be rejected, got %+v", rep.Issues)
	}
}

func TestMissingFramesDetected(t *testing.T) {
	a := baseAnim()
	a.Samples = append(a.Samples[:3], a.Samples[4:]...) // drop t=0.375
	rep := Check(a)
	if rep.OK() == false && hasFatal(rep, "MISSING_FRAME") {
		t.Fatal("missing frames should be a warning, not fatal")
	}
	if len(rep.Missing) != 1 || math.Abs(rep.Missing[0]-0.375) > 1e-9 {
		t.Fatalf("expected missing t=0.375, got %v", rep.Missing)
	}
}

func TestLoopSeamDiscontinuity(t *testing.T) {
	a := baseAnim()
	a.Samples[8].Angle = -40 // last frame no longer matches the first
	rep := Check(a)
	if !hasFatal(rep, "LOOP_SEAM") {
		t.Fatalf("broken loop seam must be rejected, got %+v", rep.Issues)
	}
	if rep.SeamOK {
		t.Fatal("SeamOK must be false")
	}
}
