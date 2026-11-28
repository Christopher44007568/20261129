package main

import (
	"fmt"
	"math"
)

const timeEpsilon = 1e-9

// Issue is a single finding from the checks.
type Issue struct {
	Fatal   bool   // fatal issues reject the clip
	Code    string // stable machine-readable code
	Message string
}

// Report collects all findings plus derived data used by the renderers.
type Report struct {
	Issues  []Issue
	Missing []float64 // grid times with no sample
	SeamOK  bool
	SeamD   float64 // pose distance across the loop seam
}

func (r *Report) add(fatal bool, code, format string, args ...any) {
	r.Issues = append(r.Issues, Issue{Fatal: fatal, Code: code, Message: fmt.Sprintf(format, args...)})
}

// OK reports whether no fatal issue was found.
func (r *Report) OK() bool {
	for _, is := range r.Issues {
		if is.Fatal {
			return false
		}
	}
	return true
}

// Check runs all validations: declared range, duplicate timestamps,
// missing frames and the loop seam.
func Check(a *Anim) *Report {
	r := &Report{SeamOK: true}

	// Declared range: any sample outside [Start, End] is a rejection.
	for _, s := range a.Samples {
		if s.T < a.Start-timeEpsilon || s.T > a.End+timeEpsilon {
			r.add(true, "OUT_OF_RANGE",
				"sample at t=%.4f is outside declared range [%.4f, %.4f]", s.T, a.Start, a.End)
		}
	}

	// Duplicate timestamps are rejected outright.
	for i := 1; i < len(a.Samples); i++ {
		if math.Abs(a.Samples[i].T-a.Samples[i-1].T) < timeEpsilon {
			r.add(true, "DUPLICATE_TIME",
				"duplicate timestamp t=%.4f (samples #%d and #%d)", a.Samples[i].T, i, i+1)
		}
	}

	// Missing frames: grid points inside the range with no sample.
	r.Missing = MissingFrames(a)
	for _, t := range r.Missing {
		r.add(false, "MISSING_FRAME", "no sample at expected frame time t=%.4f", t)
	}

	// Loop seam: the pose at End must continue the pose at Start,
	// otherwise a looping character snaps back ("闪回").
	if a.Loop && len(a.Samples) > 0 {
		first := poseAt(a.Samples, a.Start)
		last := poseAt(a.Samples, a.End)
		r.SeamD = poseDist(first, last)
		if r.SeamD > a.SeamTolerance {
			r.SeamOK = false
			r.add(true, "LOOP_SEAM",
				"loop seam discontinuity: pose delta %.2f exceeds tolerance %.2f (first/last frames do not connect)",
				r.SeamD, a.SeamTolerance)
		}
	}
	return r
}

// MissingFrames returns grid times within [Start, End] that have no sample.
func MissingFrames(a *Anim) []float64 {
	have := make(map[int64]bool, len(a.Samples))
	step := 1.0 / a.FPS
	for _, s := range a.Samples {
		k := int64(math.Round((s.T - a.Start) / step))
		have[k] = true
	}
	var missing []float64
	for k, t := range a.FrameTimes() {
		if !have[int64(k)] {
			missing = append(missing, t)
		}
	}
	return missing
}

// poseAt evaluates the pose at time t by nearest-neighbor hold
// (step interpolation), which is how sampled clips play back.
func poseAt(samples []Sample, t float64) Sample {
	best := samples[0]
	bestD := math.Abs(t - best.T)
	for _, s := range samples[1:] {
		if d := math.Abs(t - s.T); d < bestD {
			best, bestD = s, d
		}
	}
	return best
}
