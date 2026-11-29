// Package trail implements an adjustable motion-trail model with no
// third-party dependencies.
//
// The trail stores a fixed-capacity ring buffer of sampled positions. Each
// sample carries an independent strength in [0,1] that decays on every update,
// so the rendered tail fades from the newest point toward the oldest one and
// converges quickly once the subject stops.
package trail

import "math"

// Point is a position in chart space.
type Point struct {
	X float64
	Y float64
}

// Sample is one historical position together with its remaining strength.
type Sample struct {
	Pos      Point
	Strength float64
}

// Config controls the trail behavior. All values are tunable at runtime.
type Config struct {
	// MaxLength is the maximum number of historical samples retained.
	// Zero or negative disables the trail.
	MaxLength int

	// Decay is the strength multiplier applied to every existing sample on
	// each update, in the half-open range (0,1]. Lower values fade faster.
	Decay float64

	// RestThreshold is the speed (distance per update) below which the
	// subject is treated as stationary.
	RestThreshold float64

	// RestDecay is the stronger decay multiplier used while the subject is
	// stationary or paused, so the tail converges rapidly instead of lingering.
	RestDecay float64

	// StrengthFloor drops samples whose strength falls below this value.
	StrengthFloor float64
}

// Trail is a ring-buffer motion trail.
type Trail struct {
	cfg     Config
	samples []Sample
	head    int // index of the newest sample
	size    int // number of live samples
	resting bool
	last    Point
	hasLast bool
	lastSpd float64
}

// New creates a trail from a configuration, clamping invalid values.
func New(cfg Config) *Trail {
	c := cfg
	if c.MaxLength < 0 {
		c.MaxLength = 0
	}
	if c.Decay <= 0 || c.Decay > 1 {
		c.Decay = 1
	}
	if c.RestDecay <= 0 || c.RestDecay > 1 {
		c.RestDecay = c.Decay
	}
	if c.RestDecay > c.Decay {
		c.RestDecay = c.Decay
	}
	if c.StrengthFloor <= 0 || c.StrengthFloor >= 1 {
		c.StrengthFloor = 0.01
	}
	return &Trail{
		cfg:     c,
		samples: make([]Sample, c.MaxLength),
	}
}

// Config returns the current configuration.
func (t *Trail) Config() Config { return t.cfg }

// SetConfig replaces the configuration and reallocates the ring buffer when
// the capacity changes. Existing samples that still fit are preserved.
func (t *Trail) SetConfig(cfg Config) {
	next := New(cfg)
	if next.cfg.MaxLength > 0 && t.size > 0 {
		oldestFirst := t.Ordered()
		keep := oldestFirst
		if len(keep) > next.cfg.MaxLength {
			keep = keep[len(keep)-next.cfg.MaxLength:]
		}
		for _, s := range keep {
			next.push(s)
		}
		next.hasLast = t.hasLast
		next.last = t.last
		next.resting = t.resting
		next.lastSpd = t.lastSpd
	}
	*t = *next
}

// Enabled reports whether the trail retains any samples.
func (t *Trail) Enabled() bool { return t.cfg.MaxLength > 0 }

// Resting reports whether the most recent update was below the rest threshold.
func (t *Trail) Resting() bool { return t.resting }

// LastSpeed returns the speed measured on the most recent update.
func (t *Trail) LastSpeed() float64 { return t.lastSpd }

// Len returns the number of live samples.
func (t *Trail) Len() int { return t.size }

// Update advances the trail by one step.
//
// Existing samples decay first. When the distance moved since the previous
// update is at or below RestThreshold the subject is considered stationary
// (resting) and RestDecay is applied instead of Decay, making the tail shrink
// quickly while the subject pauses. A new full-strength sample is then pushed
// unless the trail is disabled.
func (t *Trail) Update(pos Point) {
	if !t.Enabled() {
		t.size = 0
		t.resting = false
		t.lastSpd = 0
		t.hasLast = true
		t.last = pos
		return
	}

	speed := 0.0
	if t.hasLast {
		speed = math.Hypot(pos.X-t.last.X, pos.Y-t.last.Y)
	}
	// The very first sample has no previous position; it must always be
	// recorded rather than treated as a stationary frame.
	t.resting = t.hasLast && speed <= t.cfg.RestThreshold
	t.lastSpd = speed

	factor := t.cfg.Decay
	if t.resting {
		factor = t.cfg.RestDecay
	}

	// Capture the newest live position before decay so rest detection does
	// not depend on ring indices that may move as expired samples drop out.
	newestPos := t.last
	if t.size > 0 {
		newestPos = t.samples[t.head].Pos
	}

	// Decay live samples in place, walking from the newest entry toward the
	// oldest. Expired samples always form a prefix in age order, so they can
	// be dropped simply by shrinking size without rebuilding the ring.
	idx := t.head
	for i := 0; i < t.size; i++ {
		t.samples[idx].Strength *= factor
		idx--
		if idx < 0 {
			idx = t.cfg.MaxLength - 1
		}
	}
	for t.size > 0 && t.samples[t.oldestIndex()].Strength < t.cfg.StrengthFloor {
		t.size--
	}
	if t.size == 0 {
		// Ring is empty: reset head so the next push starts at slot zero.
		t.head = 0
	}

	// While resting the subject occupies (nearly) the same position as the
	// newest sample; pushing another full-strength duplicate would keep the
	// tail alive forever. Only decay, so it converges to zero. On real
	// movement attach a fresh full-strength sample.
	duplicate := t.resting && newestPos == pos
	if !duplicate {
		t.push(Sample{Pos: pos, Strength: 1})
	}
	t.hasLast = true
	t.last = pos
}

// oldestIndex returns the ring index of the oldest live sample.
func (t *Trail) oldestIndex() int {
	if t.size == 1 {
		return t.head
	}
	return (t.head - t.size + 1 + t.cfg.MaxLength) % t.cfg.MaxLength
}

// push inserts a sample as the newest entry, overwriting the oldest when full.
func (t *Trail) push(s Sample) {
	if t.cfg.MaxLength <= 0 {
		return
	}
	if t.size == 0 {
		t.head = 0
		t.samples[0] = s
		t.size = 1
		return
	}
	if t.size < t.cfg.MaxLength {
		// Growing: occupy the next free slot, which is always head+1
		// because no slot has been overwritten yet.
		t.head++
		t.samples[t.head] = s
		t.size++
		return
	}
	// Full: the slot following the newest entry holds the oldest sample;
	// advancing head by one overwrites it.
	t.head = (t.head + 1) % t.cfg.MaxLength
	t.samples[t.head] = s
}

// Ordered returns live samples from oldest to newest.
func (t *Trail) Ordered() []Sample {
	if t.size == 0 {
		return nil
	}
	out := make([]Sample, 0, t.size)
	oldest := (t.head - t.size + 1 + t.cfg.MaxLength) % t.cfg.MaxLength
	for i := 0; i < t.size; i++ {
		out = append(out, t.samples[(oldest+i)%t.cfg.MaxLength])
	}
	return out
}

// Reset clears every sample and the previous-position memory.
func (t *Trail) Reset() {
	t.size = 0
	t.head = 0
	t.resting = false
	t.lastSpd = 0
	t.hasLast = false
	t.last = Point{}
	for i := range t.samples {
		t.samples[i] = Sample{}
	}
}
