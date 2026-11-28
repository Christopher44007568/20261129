package main

import (
	"math"
	"testing"
)

func TestMotionFadesToZeroAtRest(t *testing.T) {
	m := NewMotionField(Vec2{X: 1})
	for i := 0; i < 240; i++ {
		m.Advance(Vec2{X: 1500, Y: -40}, 1.0/120)
	}
	if m.Effect < 0.9 {
		t.Fatalf("dash effect did not build: %.3f", m.Effect)
	}
	last := m.Effect
	for i := 0; i < 240; i++ {
		m.Advance(Vec2{}, 1.0/120)
		if m.Effect > last+1e-9 {
			t.Fatalf("effect rose while stationary: %.4f -> %.4f", last, m.Effect)
		}
		last = m.Effect
	}
	if m.Visible() || m.Effect != 0 {
		t.Fatalf("effect should be fully cleared, got %.5f", m.Effect)
	}
	if m.Speed() != 0 {
		t.Fatalf("residual speed should be cleared, got %.5f", m.Speed())
	}
	if m.LastDir.X < 0.99 {
		t.Fatalf("last direction was not retained: %+v", m.LastDir)
	}
}

func TestMotionDoesNotFadeBelowSlowSpeed(t *testing.T) {
	m := NewMotionField(Vec2{X: 1})
	for i := 0; i < 60; i++ {
		m.Advance(Vec2{X: 120}, 1.0/120)
	}
	if !m.Visible() {
		t.Fatal("slow but real motion should keep visible lines")
	}
	if m.Effect > 0.2 {
		t.Fatalf("slow motion intensity is too high: %.3f", m.Effect)
	}
	if math.Abs(m.Direction().X-1) > 1e-6 {
		t.Fatalf("direction should follow velocity, got %+v", m.Direction())
	}
}
