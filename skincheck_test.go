package main

import (
	"math"
	"testing"
)

func defectsByKind(r *Report, k DefectKind) []Defect {
	return r.ByKind()[k]
}

func TestValidateDetectsAllDefectKinds(t *testing.T) {
	m := SampleModel()
	rep := Validate(m)
	for _, k := range []DefectKind{DefectWeightSum, DefectZeroWeight, DefectIndexRange, DefectTooManyBone} {
		if len(defectsByKind(rep, k)) == 0 {
			t.Errorf("expected at least one %s defect", k)
		}
	}
	// Every defect must name its vertex.
	for _, d := range rep.Defects {
		if d.Vertex < 0 || d.Vertex >= len(m.Vertices) {
			t.Errorf("defect %v has invalid vertex index", d)
		}
	}
}

func TestTooManyBonesReportedPerVertex(t *testing.T) {
	m := SampleModel()
	rep := Validate(m)
	ds := defectsByKind(rep, DefectTooManyBone)
	if len(ds) != 1 {
		t.Fatalf("expected exactly 1 too-many-bones defect, got %d", len(ds))
	}
	v := m.Vertices[ds[0].Vertex]
	if len(v.Influences) <= MaxInfluences {
		t.Errorf("vertex %d reported but has %d influences", ds[0].Vertex, len(v.Influences))
	}
}

func TestBadWeightsCauseSpikeUnderExtremePose(t *testing.T) {
	m := SampleModel()
	extreme := m.Poses["extreme"]
	skinned := m.SkinAll(&extreme)
	// The vertex with weight sum 1.9 ends up far from any bone chain point.
	maxR := 0.0
	for _, p := range skinned {
		if r := math.Sqrt(p[0]*p[0] + p[2]*p[2]); r > maxR {
			maxR = r
		}
	}
	if maxR < 2.0 {
		t.Errorf("expected a spike (radial distance > 2), got %.3f", maxR)
	}
}

func TestFixPreservesBindPose(t *testing.T) {
	m := SampleModel()
	if drift := m.MaxBindDrift(); drift < 0.1 {
		t.Fatalf("sample should have bind drift before fix, got %.3e", drift)
	}
	rep := Fix(m)
	if rep.BindDriftMax > 1e-9 {
		t.Errorf("bind pose changed after fix: drift %.3e at vertex %d",
			rep.BindDriftMax, rep.BindDriftVert)
	}
	// Authored positions must be untouched.
	fresh := SampleModel()
	for i := range m.Vertices {
		if m.Vertices[i].Pos != fresh.Vertices[i].Pos {
			t.Errorf("vertex %d position modified by fix", i)
		}
	}
}

func TestFixProducesCleanModel(t *testing.T) {
	m := SampleModel()
	Fix(m)
	rep := Validate(m)
	if len(rep.Defects) != 0 {
		t.Fatalf("model still defective after fix:\n%s", rep.String())
	}
	for i, v := range m.Vertices {
		sum := 0.0
		for _, inf := range v.Influences {
			sum += inf.Weight
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("vertex %d weight sum %.9f != 1 after fix", i, sum)
		}
		if len(v.Influences) > MaxInfluences {
			t.Errorf("vertex %d still has %d influences", i, len(v.Influences))
		}
	}
}

func TestFixRemovesSpike(t *testing.T) {
	m := SampleModel()
	Fix(m)
	extreme := m.Poses["extreme"]
	skinned := m.SkinAll(&extreme)
	for i, p := range skinned {
		if r := math.Sqrt(p[0]*p[0] + p[2]*p[2]); r > 2.0 {
			t.Errorf("vertex %d still spikes after fix (r=%.3f)", i, r)
		}
	}
}

func TestValidateCleanModel(t *testing.T) {
	m := SampleModel()
	Fix(m)
	if drift := m.MaxBindDrift(); drift > 1e-9 {
		t.Errorf("clean model should have zero bind drift, got %.3e", drift)
	}
}
