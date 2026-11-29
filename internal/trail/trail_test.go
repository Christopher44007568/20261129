package trail

import (
	"math"
	"testing"
)

func testConfig() Config {
	return Config{
		MaxLength:     5,
		Decay:         0.8,
		RestThreshold: 1.0,
		RestDecay:     0.25,
		StrengthFloor: 0.01,
	}
}

func TestUpdatePushesSamplesInOrder(t *testing.T) {
	tr := New(testConfig())
	for i := 0; i < 4; i++ {
		tr.Update(Point{X: float64(i) * 10, Y: 0})
	}
	got := tr.Ordered()
	if len(got) != 4 {
		t.Fatalf("Len = %d, want 4", len(got))
	}
	for i, s := range got {
		if s.Pos.X != float64(i*10) {
			t.Fatalf("Ordered[%d].Pos.X = %v, want %d", i, s.Pos.X, i*10)
		}
	}
	if got[len(got)-1].Strength != 1 {
		t.Fatalf("newest strength = %v, want 1", got[len(got)-1].Strength)
	}
}

func TestRingBufferRespectsMaxLength(t *testing.T) {
	cfg := testConfig()
	cfg.MaxLength = 3
	tr := New(cfg)
	for i := 0; i < 10; i++ {
		tr.Update(Point{X: float64(i) * 5, Y: 0})
	}
	got := tr.Ordered()
	if len(got) != 3 {
		t.Fatalf("Len = %d, want 3", len(got))
	}
	// The retained samples must be the three most recent positions.
	for i, s := range got {
		want := float64((7 + i) * 5)
		if s.Pos.X != want {
			t.Fatalf("Ordered[%d].Pos.X = %v, want %v", i, s.Pos.X, want)
		}
	}
}

func TestMovingDecayFadesOldSamples(t *testing.T) {
	tr := New(testConfig())
	for i := 0; i < 5; i++ {
		tr.Update(Point{X: float64(i) * 10, Y: 0})
	}
	got := tr.Ordered()
	// Oldest sample survived four decay rounds: 0.8^4.
	want := math.Pow(0.8, 4)
	if math.Abs(got[0].Strength-want) > 1e-9 {
		t.Fatalf("oldest strength = %v, want %v", got[0].Strength, want)
	}
	if tr.Resting() {
		t.Fatal("moving subject must not be flagged as resting")
	}
}

func TestRestConvergesFasterThanMovingDecay(t *testing.T) {
	cfg := testConfig()
	cfg.MaxLength = 64
	tr := New(cfg)

	// Build a tail with clear movement.
	for i := 0; i < 10; i++ {
		tr.Update(Point{X: float64(i) * 10, Y: 0})
	}
	before := tr.Len()
	if before != 10 {
		t.Fatalf("pre-pause Len = %d, want 10", before)
	}

	// Hold the subject still: zero movement is below RestThreshold.
	stop := Point{X: 90, Y: 0}
	for i := 0; i < 6; i++ {
		tr.Update(stop)
		if !tr.Resting() {
			t.Fatalf("pause frame %d must be flagged resting", i)
		}
	}

	// Oldest surviving sample went through five RestDecay rounds: 0.25^5
	// drops below the floor, so only recent samples remain.
	if tr.Len() >= before {
		t.Fatalf("tail did not converge: Len before=%d after=%d", before, tr.Len())
	}
	// A moving-only decay (0.8) would still retain every sample here, while
	// RestDecay (0.25) must erase the tail entirely within a few frames.
	for i := 0; i < 16; i++ {
		tr.Update(stop)
	}
	if tr.Len() != 0 {
		t.Fatalf("tail must fully converge while paused, Len = %d", tr.Len())
	}
}

func TestDisabledTrailHoldsNoSamples(t *testing.T) {
	cfg := testConfig()
	cfg.MaxLength = 0
	tr := New(cfg)
	if tr.Enabled() {
		t.Fatal("MaxLength 0 must disable the trail")
	}
	for i := 0; i < 5; i++ {
		tr.Update(Point{X: float64(i), Y: 0})
	}
	if tr.Len() != 0 || tr.Ordered() != nil {
		t.Fatal("disabled trail must never retain samples")
	}
}

func TestSetConfigShrinksBuffer(t *testing.T) {
	tr := New(testConfig())
	for i := 0; i < 5; i++ {
		tr.Update(Point{X: float64(i * 10), Y: 0})
	}
	cfg := testConfig()
	cfg.MaxLength = 2
	tr.SetConfig(cfg)
	got := tr.Ordered()
	if len(got) != 2 {
		t.Fatalf("Len after shrink = %d, want 2", len(got))
	}
	if got[0].Pos.X != 30 || got[1].Pos.X != 40 {
		t.Fatalf("shrink kept wrong samples: %+v", got)
	}
}

func TestResetClearsTrail(t *testing.T) {
	tr := New(testConfig())
	tr.Update(Point{X: 1, Y: 1})
	tr.Reset()
	if tr.Len() != 0 || tr.Resting() || tr.LastSpeed() != 0 {
		t.Fatal("Reset must clear samples and motion state")
	}
}
