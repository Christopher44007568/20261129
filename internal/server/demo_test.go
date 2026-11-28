package server

import (
	"bytes"
	"strings"
	"testing"

	"objcheck/internal/obj"
)

func TestDemoContainsRepairableDefects(t *testing.T) {
	data := demoOBJ()
	mesh, err := obj.Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("demo does not parse: %v", err)
	}
	audit := obj.Analyze(mesh)
	if audit.Stats.Fixed == 0 {
		t.Fatal("demo should include repairable defects")
	}
	if audit.Stats.WindingIssues == 0 || audit.Stats.NormalIssues == 0 || audit.Stats.UVIssues == 0 {
		t.Fatalf("demo is missing one of its defect classes: %+v", audit.Stats)
	}
	if audit.Stats.MirroredUVIslands != 1 {
		t.Fatalf("MirroredUVIslands = %d, want 1 (%+v)", audit.Stats.MirroredUVIslands, audit.UVIslands)
	}
	if audit.Stats.UVIslands != 4 {
		t.Fatalf("UVIslands = %d, want 4", audit.Stats.UVIslands)
	}

	repaired, err := Analyze(data, "demo.obj")
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	reparsed, err := obj.Parse(strings.NewReader(repaired.CorrectedOBJ))
	if err != nil {
		t.Fatalf("repaired OBJ does not parse: %v", err)
	}
	second := obj.Analyze(reparsed)
	if second.Stats.WindingIssues != 0 || second.Stats.NormalIssues != 0 || second.Stats.UVIssues != 0 {
		t.Fatalf("repair is not idempotent: %+v", second.Stats)
	}
	if second.Stats.MirroredUVIslands != 1 || second.Stats.MixedUVIslands != 0 {
		t.Fatalf("mirrored UV island was not preserved cleanly: %+v", second.UVIslands)
	}
}
