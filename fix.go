package main

import (
	"fmt"
	"sort"
)

// FixAction records one automatic repair applied to a vertex.
type FixAction struct {
	Vertex int
	Detail string
}

type boneWeight struct {
	bone int
	w    float64
}

// FixReport summarises an auto-fix pass.
type FixReport struct {
	Actions       []FixAction
	BindDriftMax  float64 // max bind-pose displacement caused by the fix
	BindDriftVert int
}

func (r *FixReport) String() string {
	s := fmt.Sprintf("%d fix action(s); bind-pose drift: max %.3e (vertex %d)",
		len(r.Actions), r.BindDriftMax, r.BindDriftVert)
	return s
}

// Fix repairs skinning defects in place:
//   - drops out-of-range bone indices
//   - drops zero-weight influences
//   - merges duplicate bone entries
//   - keeps only the strongest MaxInfluences influences
//   - renormalizes weights to sum to 1
//
// Renormalization preserves the authored bind pose: at bind pose every skin
// matrix is identity, so a vertex with sum w != 1 was displayed displaced;
// normalizing restores the authored position rather than moving it.
func Fix(m *Model) *FixReport {
	rep := &FixReport{BindDriftVert: -1}
	for vi := range m.Vertices {
		v := &m.Vertices[vi]
		orig := len(v.Influences)

		merged := map[int]float64{}
		order := []int{}
		droppedBad, droppedZero := 0, 0
		for _, inf := range v.Influences {
			if inf.Bone < 0 || inf.Bone >= len(m.Bones) {
				droppedBad++
				continue
			}
			if inf.Weight > -ZeroWeightEps && inf.Weight < ZeroWeightEps {
				droppedZero++
				continue
			}
			if _, ok := merged[inf.Bone]; !ok {
				order = append(order, inf.Bone)
			}
			merged[inf.Bone] += inf.Weight
		}
		if droppedBad > 0 {
			rep.Actions = append(rep.Actions, FixAction{vi,
				fmt.Sprintf("dropped %d out-of-range bone index(es)", droppedBad)})
		}
		if droppedZero > 0 {
			rep.Actions = append(rep.Actions, FixAction{vi,
				fmt.Sprintf("dropped %d zero-weight influence(s)", droppedZero)})
		}
		if len(merged) < orig-droppedBad-droppedZero {
			rep.Actions = append(rep.Actions, FixAction{vi, "merged duplicate bone entries"})
		}

		// Clamp negative weights to zero, then keep the top influences.
		list := make([]boneWeight, 0, len(merged))
		for _, b := range order {
			w := merged[b]
			if w < 0 {
				rep.Actions = append(rep.Actions, FixAction{vi,
					fmt.Sprintf("clamped negative weight %.6f on bone %d", w, b)})
				w = 0
			}
			if w > 0 {
				list = append(list, boneWeight{b, w})
			}
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].w != list[j].w {
				return list[i].w > list[j].w
			}
			return list[i].bone < list[j].bone
		})
		if len(list) > MaxInfluences {
			rep.Actions = append(rep.Actions, FixAction{vi,
				fmt.Sprintf("trimmed %d -> %d influences (kept strongest)",
					len(list), MaxInfluences)})
			list = list[:MaxInfluences]
		}

		sum := 0.0
		for _, e := range list {
			sum += e.w
		}
		switch {
		case sum <= ZeroWeightEps:
			// Nothing usable left: bind fully to bone 0 so the vertex
			// follows the root instead of collapsing to the origin.
			list = []boneWeight{{0, 1}}
			rep.Actions = append(rep.Actions, FixAction{vi,
				"no usable influence; bound to bone 0 with weight 1"})
		case sum != 1:
			rep.Actions = append(rep.Actions, FixAction{vi,
				fmt.Sprintf("renormalized weight sum %.6f -> 1", sum)})
		}
		inf := make([]Influence, len(list))
		for i, e := range list {
			inf[i] = Influence{Bone: e.bone, Weight: e.w / sumOf(list)}
		}
		v.Influences = inf
	}

	// Verify the bind pose: skinned bind positions must equal authored ones.
	skinned := m.SkinAll(nil)
	for i, p := range skinned {
		if d := p.Sub(m.Vertices[i].Pos).Len(); d > rep.BindDriftMax {
			rep.BindDriftMax = d
			rep.BindDriftVert = i
		}
	}
	return rep
}

func sumOf(list []boneWeight) float64 {
	s := 0.0
	for _, e := range list {
		s += e.w
	}
	return s
}
