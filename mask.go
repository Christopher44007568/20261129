package main

import "math"

type Capsule struct {
	A, B Vec2
	R    float64
}

type Ellipse struct {
	C      Vec2
	R      Vec2
	Rotate float64
}

type SubjectMask struct {
	Body []Capsule
	Head Ellipse
	Face Ellipse
}

func (e Ellipse) local(p Vec2) Vec2 {
	d := p.Sub(e.C)
	s, c := math.Sin(-e.Rotate), math.Cos(-e.Rotate)
	return Vec2{d.X*c - d.Y*s, d.X*s + d.Y*c}
}

func (e Ellipse) Contains(p Vec2) bool {
	q := e.local(p)
	return q.X*q.X/(e.R.X*e.R.X)+q.Y*q.Y/(e.R.Y*e.R.Y) <= 1
}

func (e Ellipse) Expanded(margin float64) Ellipse {
	return Ellipse{C: e.C, R: Vec2{e.R.X + margin, e.R.Y + margin}, Rotate: e.Rotate}
}

func (c Capsule) Contains(p Vec2) bool {
	return pointSegmentDistance(p, c.A, c.B) <= c.R
}

func (m SubjectMask) Clear(p Vec2, pad float64) bool {
	if m.Head.Expanded(pad).Contains(p) || m.Face.Expanded(pad).Contains(p) {
		return false
	}
	for _, s := range m.Body {
		if pointSegmentDistance(p, s.A, s.B) <= s.R+pad {
			return false
		}
	}
	return true
}

// ClearSegment conservatively rejects a stroked line if any sample enters the
// body or the face protection ellipse. Speed-line widths are included.
func (m SubjectMask) ClearSegment(a, b Vec2, halfWidth float64) bool {
	d := b.Sub(a)
	steps := int(math.Ceil(d.Len() / 5))
	if steps < 12 {
		steps = 12
	}
	pad := halfWidth + 1.5
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		if !m.Clear(a.Add(d.Mul(t)), pad) {
			return false
		}
	}
	return true
}

func (m SubjectMask) FaceClearSegment(a, b Vec2, halfWidth float64) bool {
	face := m.Face.Expanded(halfWidth + 4)
	d := b.Sub(a)
	steps := int(math.Ceil(d.Len() / 4))
	if steps < 8 {
		steps = 8
	}
	for i := 0; i <= steps; i++ {
		if face.Contains(a.Add(d.Mul(float64(i) / float64(steps)))) {
			return false
		}
	}
	return true
}

func pointSegmentDistance(p, a, b Vec2) float64 {
	ab := b.Sub(a)
	den := ab.Dot(ab)
	if den < 1e-9 {
		return p.Sub(a).Len()
	}
	t := clamp(p.Sub(a).Dot(ab)/den, 0, 1)
	return p.Sub(a.Add(ab.Mul(t))).Len()
}

func segmentDistance(a0, a1, b0, b1 Vec2) float64 {
	if segmentsIntersect(a0, a1, b0, b1) {
		return 0
	}
	return math.Min(
		math.Min(pointSegmentDistance(a0, b0, b1), pointSegmentDistance(a1, b0, b1)),
		math.Min(pointSegmentDistance(b0, a0, a1), pointSegmentDistance(b1, a0, a1)),
	)
}

func segmentsIntersect(a, b, c, d Vec2) bool {
	ab, cd := b.Sub(a), d.Sub(c)
	den := ab.Cross(cd)
	if math.Abs(den) < 1e-9 {
		return false
	}
	t := c.Sub(a).Cross(cd) / den
	u := c.Sub(a).Cross(ab) / den
	return t >= 0 && t <= 1 && u >= 0 && u <= 1
}
