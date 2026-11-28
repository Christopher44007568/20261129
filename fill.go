package main

import (
	"math"
	"sort"
)

// FillMissing returns a new sample list that contains every original sample
// unchanged (same timestamps, same poses, same events) plus linearly
// interpolated samples at the missing grid times. Original event times are
// never shifted, merged or overwritten.
func FillMissing(a *Anim) []Sample {
	missing := MissingFrames(a)
	if len(missing) == 0 {
		out := make([]Sample, len(a.Samples))
		copy(out, a.Samples)
		return out
	}
	out := make([]Sample, 0, len(a.Samples)+len(missing))
	out = append(out, a.Samples...)
	for _, t := range missing {
		out = append(out, interpolate(a.Samples, t))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T < out[j].T })
	return out
}

// interpolate computes the linear blend of the two samples bracketing t.
// Callers must guarantee t does not coincide with an existing sample time;
// if it does, the original sample is returned verbatim so event times and
// poses stay untouched.
func interpolate(samples []Sample, t float64) Sample {
	if len(samples) == 0 {
		return Sample{T: t}
	}
	for _, s := range samples {
		if math.Abs(s.T-t) < timeEpsilon {
			return s
		}
	}
	// Find bracketing neighbors (samples are sorted by T).
	var lo, hi *Sample
	for i := range samples {
		if samples[i].T < t {
			lo = &samples[i]
		}
		if samples[i].T > t && hi == nil {
			hi = &samples[i]
		}
	}
	switch {
	case lo == nil:
		s := *hi
		s.T = t
		s.Event = ""
		return s
	case hi == nil:
		s := *lo
		s.T = t
		s.Event = ""
		return s
	}
	u := (t - lo.T) / (hi.T - lo.T)
	return Sample{
		T:     t,
		Angle: lo.Angle + u*(hi.Angle-lo.Angle),
		X:     lo.X + u*(hi.X-lo.X),
		Y:     lo.Y + u*(hi.Y-lo.Y),
	}
}
