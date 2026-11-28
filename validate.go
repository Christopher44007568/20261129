package main

import (
	"fmt"
	"sort"
	"strings"
)

const (
	// WeightSumTol is the allowed deviation of a vertex weight sum from 1.
	WeightSumTol = 1e-4
	// ZeroWeightEps treats |weight| below this as a zero-weight entry.
	ZeroWeightEps = 1e-8
	// MaxInfluences is the hardware-style per-vertex bone limit.
	MaxInfluences = 4
)

// DefectKind classifies a per-vertex skinning defect.
type DefectKind string

const (
	DefectWeightSum   DefectKind = "weight-sum"     // weights do not sum to 1
	DefectZeroWeight  DefectKind = "zero-weight"    // explicit zero-weight entries
	DefectIndexRange  DefectKind = "index-range"    // bone index out of range
	DefectTooManyBone DefectKind = "too-many-bones" // more than 4 influences
	DefectNoInfluence DefectKind = "no-influence"   // no usable bone at all
)

// Defect describes one problem found on one vertex.
type Defect struct {
	Vertex int
	Kind   DefectKind
	Detail string
}

func (d Defect) String() string {
	return fmt.Sprintf("vertex %d [%s] %s", d.Vertex, d.Kind, d.Detail)
}

// Report is the full validation result for a model.
type Report struct {
	Defects []Defect
}

func (r *Report) ByKind() map[DefectKind][]Defect {
	out := map[DefectKind][]Defect{}
	for _, d := range r.Defects {
		out[d.Kind] = append(out[d.Kind], d)
	}
	return out
}

// Vertices returns the sorted set of defective vertex indices.
func (r *Report) Vertices() []int {
	set := map[int]bool{}
	for _, d := range r.Defects {
		set[d.Vertex] = true
	}
	out := make([]int, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func (r *Report) String() string {
	if len(r.Defects) == 0 {
		return "OK: no skinning defects found"
	}
	var b strings.Builder
	byKind := r.ByKind()
	kinds := []DefectKind{DefectWeightSum, DefectZeroWeight, DefectIndexRange, DefectTooManyBone, DefectNoInfluence}
	for _, k := range kinds {
		ds := byKind[k]
		if len(ds) == 0 {
			continue
		}
		fmt.Fprintf(&b, "%s: %d defect(s)\n", k, len(ds))
		for _, d := range ds {
			fmt.Fprintf(&b, "  %s\n", d.String())
		}
	}
	fmt.Fprintf(&b, "total: %d defect(s) on %d vertex(es)\n", len(r.Defects), len(r.Vertices()))
	return b.String()
}

// Validate checks every vertex for weight-sum, zero-weight, index-range
// and influence-count problems.
func Validate(m *Model) *Report {
	r := &Report{}
	for vi, v := range m.Vertices {
		sum := 0.0
		usable := 0
		zeroCount := 0
		badIndex := []int{}
		for _, inf := range v.Influences {
			if inf.Bone < 0 || inf.Bone >= len(m.Bones) {
				badIndex = append(badIndex, inf.Bone)
				continue
			}
			if inf.Weight > -ZeroWeightEps && inf.Weight < ZeroWeightEps {
				zeroCount++
				continue
			}
			sum += inf.Weight
			usable++
		}
		if len(badIndex) > 0 {
			r.Defects = append(r.Defects, Defect{vi, DefectIndexRange,
				fmt.Sprintf("bone index out of range [0,%d): %v", len(m.Bones), badIndex)})
		}
		if zeroCount > 0 {
			r.Defects = append(r.Defects, Defect{vi, DefectZeroWeight,
				fmt.Sprintf("%d zero-weight influence(s)", zeroCount)})
		}
		if usable == 0 {
			r.Defects = append(r.Defects, Defect{vi, DefectNoInfluence,
				"vertex has no usable bone influence"})
			continue
		}
		if d := sum - 1; d > WeightSumTol || d < -WeightSumTol {
			r.Defects = append(r.Defects, Defect{vi, DefectWeightSum,
				fmt.Sprintf("weight sum %.6f != 1 (delta %+.6f)", sum, d)})
		}
		if usable > MaxInfluences {
			r.Defects = append(r.Defects, Defect{vi, DefectTooManyBone,
				fmt.Sprintf("%d influences exceed limit %d", usable, MaxInfluences)})
		}
	}
	return r
}
