package main

import (
	"math"
)

// SampleModel builds a skinned "limb" (cylinder along +Y, 6 bones) with
// deliberately injected weight defects for demonstrating the checker.
func SampleModel() *Model {
	const (
		boneCount = 6
		sides     = 10
		rings     = 13
		segLen    = 0.6
		radius    = 0.35
	)
	m := &Model{Poses: map[string]Pose{}}

	for i := 0; i < boneCount; i++ {
		b := Bone{Name: "bone" + itoa(i), Parent: i - 1}
		if i > 0 {
			b.Translate = Vec3{0, segLen, 0}
		}
		m.Bones = append(m.Bones, b)
	}

	height := segLen * float64(boneCount-1)
	for r := 0; r < rings; r++ {
		y := height * float64(r) / float64(rings-1)
		// Position between bones determines the blend pair.
		t := y / segLen
		b0 := int(math.Floor(t))
		if b0 >= boneCount-1 {
			b0 = boneCount - 2
		}
		w1 := t - float64(b0)
		for s := 0; s < sides; s++ {
			a := 2 * math.Pi * float64(s) / float64(sides)
			pos := Vec3{radius * math.Cos(a), y, radius * math.Sin(a)}
			inf := []Influence{}
			if 1-w1 > 1e-9 {
				inf = append(inf, Influence{Bone: b0, Weight: 1 - w1})
			}
			if w1 > 1e-9 {
				inf = append(inf, Influence{Bone: b0 + 1, Weight: w1})
			}
			m.Vertices = append(m.Vertices, Vertex{Pos: pos, Influences: inf})
		}
	}
	for r := 0; r < rings-1; r++ {
		for s := 0; s < sides; s++ {
			a := r*sides + s
			b := r*sides + (s+1)%sides
			c := a + sides
			d := b + sides
			m.Faces = append(m.Faces, [3]int{a, c, b}, [3]int{b, c, d})
		}
	}

	injectDefects(m, boneCount)

	// Extreme pose: strong cumulative bends to expose bad weights.
	m.Poses["extreme"] = Pose{Name: "extreme", Rotations: []PoseRotation{
		{Bone: 1, Axis: Vec3{0, 0, 1}, Angle: 1.2},
		{Bone: 2, Axis: Vec3{1, 0, 0}, Angle: 1.5},
		{Bone: 3, Axis: Vec3{0, 0, 1}, Angle: -1.4},
		{Bone: 4, Axis: Vec3{1, 0, 0}, Angle: 1.8},
		{Bone: 5, Axis: Vec3{0, 1, 0}, Angle: 1.1},
	}}
	return m
}

// injectDefects corrupts a deterministic set of vertices.
func injectDefects(m *Model, boneCount int) {
	n := len(m.Vertices)
	at := func(k int) *Vertex { return &m.Vertices[(k*37+11)%n] }

	// Weight sum != 1 (the "long spike" source under animation).
	v := at(1)
	v.Influences[0].Weight *= 0.4 // sum 0.4
	v = at(2)
	v.Influences = append(v.Influences, Influence{Bone: 3, Weight: 0.9}) // sum ~1.9

	// Zero-weight entries.
	v = at(3)
	v.Influences = append(v.Influences, Influence{Bone: 0, Weight: 0})

	// Out-of-range bone indices.
	v = at(4)
	v.Influences = append(v.Influences, Influence{Bone: boneCount + 7, Weight: 0.5})
	v = at(5)
	v.Influences = append(v.Influences, Influence{Bone: -2, Weight: 0.3})

	// More than 4 influences on a single vertex.
	v = at(6)
	v.Influences = []Influence{
		{Bone: 0, Weight: 0.30},
		{Bone: 1, Weight: 0.25},
		{Bone: 2, Weight: 0.20},
		{Bone: 3, Weight: 0.15},
		{Bone: 4, Weight: 0.10},
	}

	// Combined: bad sum plus zero weight plus duplicate bone.
	v = at(7)
	v.Influences = append(v.Influences,
		Influence{Bone: v.Influences[0].Bone, Weight: 0.2},
		Influence{Bone: 2, Weight: 0},
	)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [8]byte
	p := len(buf)
	for i > 0 {
		p--
		buf[p] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[p:])
}
