package main

// PoseGlobals evaluates world-space bone matrices for a pose. A nil pose
// yields the bind pose.
func (m *Model) PoseGlobals(pose *Pose) []Mat4 {
	extra := map[int]Mat4{}
	if pose != nil {
		for _, r := range pose.Rotations {
			rot := RotateAxis(r.Axis, r.Angle)
			if prev, ok := extra[r.Bone]; ok {
				extra[r.Bone] = prev.Mul(rot)
			} else {
				extra[r.Bone] = rot
			}
		}
	}
	g := make([]Mat4, len(m.Bones))
	for i, b := range m.Bones {
		l := b.BindLocal()
		if r, ok := extra[i]; ok {
			l = l.Mul(r)
		}
		if b.Parent >= 0 {
			g[i] = g[b.Parent].Mul(l)
		} else {
			g[i] = l
		}
	}
	return g
}

// SkinMatrices returns per-bone skinning matrices G_i * invBind_i.
func (m *Model) SkinMatrices(pose *Pose) []Mat4 {
	bind := m.BindGlobals()
	g := m.PoseGlobals(pose)
	out := make([]Mat4, len(m.Bones))
	for i := range out {
		out[i] = g[i].Mul(InvertRigid(bind[i]))
	}
	return out
}

// SkinVertex applies linear blend skinning to one vertex.
func SkinVertex(v Vertex, skin []Mat4) Vec3 {
	var acc Mat4
	for _, inf := range v.Influences {
		if inf.Bone < 0 || inf.Bone >= len(skin) || inf.Weight == 0 {
			continue
		}
		acc = acc.Add(skin[inf.Bone].Scale(inf.Weight))
	}
	return acc.ApplyAffine(v.Pos)
}

// SkinAll skins every vertex of the model under the given pose.
func (m *Model) SkinAll(pose *Pose) []Vec3 {
	skin := m.SkinMatrices(pose)
	out := make([]Vec3, len(m.Vertices))
	for i, v := range m.Vertices {
		out[i] = SkinVertex(v, skin)
	}
	return out
}

// MaxBindDrift reports the largest distance between skinned bind-pose
// positions and the authored vertex positions. For a well-formed model
// (weights summing to 1) this is ~0.
func (m *Model) MaxBindDrift() float64 {
	skinned := m.SkinAll(nil)
	maxD := 0.0
	for i, p := range skinned {
		if d := p.Sub(m.Vertices[i].Pos).Len(); d > maxD {
			maxD = d
		}
	}
	return maxD
}
