package main

import "math"

const (
	referenceSpeed = 1500.0
	stillSpeed     = 12.0
)

// MotionField turns a sampled target velocity into the softer velocity and
// visual energy used by the speed-line generator. Direction is kept after a
// stop so residual lines still trail along the last real movement.
type MotionField struct {
	Velocity   Vec2
	Effect     float64
	LastDir    Vec2
	Stationary float64
}

func NewMotionField(dir Vec2) MotionField {
	d := dir.Normalized()
	if d.Len() == 0 {
		d = Vec2{X: 1}
	}
	return MotionField{LastDir: d}
}

func (m *MotionField) Advance(target Vec2, dt float64) {
	if dt <= 0 {
		return
	}
	speed := target.Len()
	if speed > stillSpeed {
		if target.Normalized().Dot(m.LastDir) < -0.15 && m.Effect > 0.2 {
			m.Effect *= math.Exp(-dt * 9)
		}
		m.LastDir = target.Normalized()
		m.Stationary = 0
	} else {
		m.Stationary += dt
	}

	follow := 1 - math.Exp(-dt*24)
	m.Velocity = lerpVec(m.Velocity, target, follow)
	if speed < stillSpeed && m.Stationary > 0.16 {
		m.Velocity = m.Velocity.Mul(math.Exp(-dt * 14))
	}
	targetEffect := clamp(m.Velocity.Len()/referenceSpeed, 0, 1)
	if targetEffect < m.Effect {
		m.Effect += (targetEffect - m.Effect) * (1 - math.Exp(-dt*7.5))
	} else {
		m.Effect += (targetEffect - m.Effect) * (1 - math.Exp(-dt*15))
	}

	if m.Stationary > 0.24 {
		m.Effect *= math.Exp(-dt * 9)
	}
	if m.Stationary > 0.5 && m.Effect < 0.012 {
		m.Effect = 0
		m.Velocity = Vec2{}
	}
}

func (m MotionField) Speed() float64 {
	return m.Velocity.Len()
}

func (m MotionField) Direction() Vec2 {
	if d := m.Velocity.Normalized(); d.Len() > 0 {
		return d
	}
	return m.LastDir
}

func (m MotionField) Visible() bool {
	return m.Effect >= 0.012
}
