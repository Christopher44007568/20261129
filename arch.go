package main

import "math"

type Vec2 struct {
	X float64
	Y float64
}

type Arch struct {
	Bottom   float64
	Shoulder float64
	Apex     float64
	Half     float64
}

func (a Arch) HalfWidthAt(v float64) float64 {
	if v <= a.Shoulder {
		return a.Half
	}
	if v >= a.Apex {
		return 0
	}
	t := (v - a.Shoulder) / (a.Apex - a.Shoulder)
	return a.Half * math.Pow(math.Max(0, 1-math.Pow(t, 1.72)), 0.62)
}

func (a Arch) Contains(u, v float64) bool {
	if v < a.Bottom || v > a.Apex {
		return false
	}
	return math.Abs(u) <= a.HalfWidthAt(v)
}

func (a Arch) ContainsMargin(u, v, margin float64) bool {
	return a.Clearance(u, v) >= margin
}

func (a Arch) Clearance(u, v float64) float64 {
	side := (a.HalfWidthAt(v) - math.Abs(u))
	if v < a.Bottom {
		return math.Min(side, v-a.Bottom)
	}
	if v > a.Apex {
		return math.Min(side, a.Apex-v)
	}
	if v <= a.Shoulder {
		return math.Min(side, v-a.Bottom)
	}
	span := a.Apex - a.Shoulder
	t := (v - a.Shoulder) / span
	if t <= 0 || t >= 1 {
		return side
	}
	base := math.Max(0, 1-math.Pow(t, 1.72))
	dhw := -0.62 * math.Pow(math.Max(base, 1e-9), -0.38) *
		(1.72 * math.Pow(t, 0.72)) * a.Half / span
	distance := side / math.Hypot(1, dhw)
	distance = math.Min(distance, (a.Apex-v)/math.Max(math.Abs(dhw), 0.08))
	return distance
}

type WindowView struct {
	CX      float64
	BottomY float64
	SX      float64
	SY      float64
	Inner   Arch
	Outer   Arch
}

func defaultWindowView() WindowView {
	return WindowView{
		CX:      800,
		BottomY: 930,
		SX:      360,
		SY:      315,
		Inner: Arch{
			Bottom: -1.30, Shoulder: 0.26, Apex: 1.32, Half: 1.0,
		},
		Outer: Arch{
			Bottom: -1.39, Shoulder: 0.27, Apex: 1.45, Half: 1.14,
		},
	}
}

func (w WindowView) UV(x, y float64) (float64, float64) {
	u := (x - w.CX) / w.SX
	v := w.Inner.Bottom + (w.BottomY-y)/w.SY
	return u, v
}

func (w WindowView) Screen(u, v float64) (float64, float64) {
	x := w.CX + u*w.SX
	y := w.BottomY - (v-w.Inner.Bottom)*w.SY
	return x, y
}

func pixelArchCoverage(w WindowView, x, y int, outer bool) float64 {
	const offsets = 0.25
	hits := 0
	for sy := 0; sy < 2; sy++ {
		for sx := 0; sx < 2; sx++ {
			px := float64(x) + offsets + float64(sx)*0.5
			py := float64(y) + offsets + float64(sy)*0.5
			u, v := w.UV(px, py)
			if outer {
				if w.Outer.Contains(u, v) {
					hits++
				}
			} else if w.Inner.Contains(u, v) {
				hits++
			}
		}
	}
	return float64(hits) * 0.25
}
