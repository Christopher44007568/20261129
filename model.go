package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

// Sample is one animation keyframe: a pose at an absolute time in seconds.
type Sample struct {
	T     float64 `json:"t"`     // seconds, must be within [Start, End]
	Angle float64 `json:"angle"` // arm rotation in degrees
	X     float64 `json:"x"`     // horizontal offset in pixels
	Y     float64 `json:"y"`     // vertical offset in pixels (positive = up)
	Event string  `json:"event,omitempty"`
}

// Anim describes a sampled animation clip with a declared time range.
type Anim struct {
	Name          string   `json:"name"`
	FPS           float64  `json:"fps"`
	Start         float64  `json:"start"`
	End           float64  `json:"end"`
	Loop          bool     `json:"loop"`
	SeamTolerance float64  `json:"seamTolerance"` // max allowed pose delta across the loop seam, in "pose units"
	Samples       []Sample `json:"samples"`
}

// LoadAnim reads and minimally normalizes an animation description.
func LoadAnim(path string) (*Anim, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a Anim
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if a.FPS <= 0 {
		return nil, fmt.Errorf("fps must be positive, got %v", a.FPS)
	}
	if !(a.End > a.Start) {
		return nil, fmt.Errorf("end (%v) must be greater than start (%v)", a.End, a.Start)
	}
	if a.SeamTolerance == 0 {
		a.SeamTolerance = 8 // sensible default in pose units
	}
	sort.SliceStable(a.Samples, func(i, j int) bool { return a.Samples[i].T < a.Samples[j].T })
	return &a, nil
}

// FrameTimes returns the expected sample grid: Start + k/FPS for all grid
// points within [Start, End].
func (a *Anim) FrameTimes() []float64 {
	var out []float64
	step := 1.0 / a.FPS
	n := int(math.Round((a.End - a.Start) / step))
	for k := 0; k <= n; k++ {
		t := a.Start + float64(k)*step
		if t <= a.End+1e-9 {
			out = append(out, t)
		}
	}
	return out
}

// poseDist measures how far two poses are, in "pose units"
// (degrees count 1:1, pixels count 1:1).
func poseDist(p, q Sample) float64 {
	da := math.Abs(p.Angle - q.Angle)
	dx := math.Abs(p.X - q.X)
	dy := math.Abs(p.Y - q.Y)
	return math.Max(da, math.Max(dx, dy))
}
