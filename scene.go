package main

import "math"

type Phase int

const (
	PhaseCharge Phase = iota
	PhaseDash
	PhaseStop
)

func (p Phase) Name() string {
	switch p {
	case PhaseCharge:
		return "charge"
	case PhaseDash:
		return "dash"
	default:
		return "stop"
	}
}

func (p Phase) Label() string {
	switch p {
	case PhaseCharge:
		return "CHARGE"
	case PhaseDash:
		return "DASH"
	default:
		return "STOP"
	}
}

type Frame struct {
	Phase  Phase
	Time   float64
	Motion MotionField
	Figure Figure
	Lines  []SpeedLine
}

type velocityKey struct {
	time  float64
	value Vec2
}

type frameTime struct {
	time  float64
	phase Phase
}

func BuildFrames() []Frame {
	keys := []velocityKey{
		{time: 0.00, value: Vec2{X: 165, Y: -22}},
		{time: 0.50, value: Vec2{X: 1500, Y: -46}},
		{time: 0.88, value: Vec2{}},
	}
	shots := []frameTime{
		{time: 0.38, phase: PhaseCharge},
		{time: 0.78, phase: PhaseDash},
		{time: 1.42, phase: PhaseStop},
	}
	motion := NewMotionField(Vec2{X: 1, Y: -0.04})
	frames := make([]Frame, 0, len(shots))
	dt := 1.0 / 240
	t := 0.0
	keyIndex := 0
	for _, shot := range shots {
		for t < shot.time-1e-9 {
			step := math.Min(dt, shot.time-t)
			for keyIndex+1 < len(keys) && t >= keys[keyIndex+1].time {
				keyIndex++
			}
			motion.Advance(keys[keyIndex].value, step)
			t += step
		}
		figure := MakeFigure(shot.phase)
		center := figure.Hip.Add(figure.Chest).Mul(0.5)
		lines := GenerateSpeedLines(figure.Mask, motion, LineConfig{
			Seed:      51051 + int64(shot.phase)*977,
			Center:    center,
			MaxRadius: 760,
		})
		frames = append(frames, Frame{
			Phase: shot.phase, Time: shot.time,
			Motion: motion, Figure: figure, Lines: lines,
		})
	}
	return frames
}
