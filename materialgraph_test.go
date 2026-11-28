package main

import (
	"sort"
	"testing"
)

func TestCycleMarksEverySCCNode(t *testing.T) {
	graph := demoGraph()
	analysis := Analyze(graph)
	if len(analysis.CycleGroups) != 1 {
		t.Fatalf("cycle groups = %d, want 1", len(analysis.CycleGroups))
	}
	group := analysis.CycleGroups[0]
	want := []string{"clampB", "mathAdd", "mathPow"}
	sort.Strings(want)
	got := append([]string(nil), group.Nodes...)
	sort.Strings(got)
	if len(got) != len(want) {
		t.Fatalf("cycle nodes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cycle nodes = %v, want %v", got, want)
		}
		if !analysis.Flags[got[i]].Cycle {
			t.Errorf("node %s in SCC is not marked as cycle", got[i])
		}
	}
	if analysis.Flags["rampB"].Cycle {
		t.Error("downstream ramp must not be marked as part of the SCC")
	}
	out := analysis.Output("outB")
	if out == nil || out.Valid || out.PreviewMode != "diagnostic-cycle" {
		t.Fatalf("outB report = %+v, want blocked cycle preview", out)
	}
	if len(out.Cycles) != 1 || len(out.Cycles[0].Nodes) != 3 {
		t.Fatalf("outB cycles = %+v, want all three loop nodes", out.Cycles)
	}
}

func TestCyclePathClosesAndCoversGroup(t *testing.T) {
	graph := demoGraph()
	analysis := Analyze(graph)
	group := analysis.CycleGroups[0]
	if len(group.Path) != len(group.Nodes)+1 {
		t.Fatalf("cycle path length = %d, group size = %d", len(group.Path), len(group.Nodes))
	}
	if group.Path[0] != group.Path[len(group.Path)-1] {
		t.Fatalf("cycle path is not closed: %v", group.Path)
	}
	seen := make(map[string]bool)
	for _, id := range group.Path[:len(group.Path)-1] {
		seen[id] = true
	}
	for _, id := range group.Nodes {
		if !seen[id] {
			t.Errorf("cycle path omits SCC node %s", id)
		}
	}
}

func TestStrictPortTypeMismatch(t *testing.T) {
	graph := demoGraph()
	analysis := Analyze(graph)
	out := analysis.Output("outC")
	if out == nil || out.Valid || out.PreviewMode != "diagnostic-type" {
		t.Fatalf("outC report = %+v, want blocked type preview", out)
	}
	if len(out.TypeErrors) != 1 {
		t.Fatalf("outC type errors = %d, want 1", len(out.TypeErrors))
	}
	issue := out.TypeErrors[0]
	if issue.Edge.FromNode != "rampC" || issue.Edge.FromPort != "Color" ||
		issue.Edge.ToNode != "principledC" || issue.Edge.ToPort != "Roughness" {
		t.Fatalf("unexpected mismatch edge: %+v", issue.Edge)
	}
	if issue.FromType != TypeColor || issue.ToType != TypeFloat {
		t.Fatalf("mismatch types = %s -> %s, want COLOR -> FLOAT", issue.FromType, issue.ToType)
	}
	if !issue.Blocking {
		t.Error("type mismatch feeding a material output must be blocking")
	}
	if !analysis.Flags["rampC"].TypeError || !analysis.Flags["principledC"].TypeError {
		t.Error("both endpoints of a blocking mismatch should be marked")
	}
	if outB := analysis.Output("outB"); len(outB.TypeErrors) != 0 {
		t.Errorf("cycle output should not invent type errors: %+v", outB.TypeErrors)
	}
	if outA := analysis.Output("outA"); outA == nil || !outA.Valid {
		t.Fatal("healthy output A must stay valid")
	}
}

func TestDeadNodesAndPrunePreserveMaterial(t *testing.T) {
	graph := demoGraph()
	analysis := Analyze(graph)
	wantDead := []string{"rampD", "valueD", "voronoiD"}
	sort.Strings(wantDead)
	if len(analysis.Dead) != len(wantDead) {
		t.Fatalf("dead nodes = %v, want %v", analysis.Dead, wantDead)
	}
	for i := range wantDead {
		if analysis.Dead[i] != wantDead[i] {
			t.Fatalf("dead nodes = %v, want %v", analysis.Dead, wantDead)
		}
		if !analysis.Flags[wantDead[i]].Dead {
			t.Errorf("dead node %s is not marked", wantDead[i])
		}
	}

	before, err := CompileMaterial(graph, "outA")
	if err != nil {
		t.Fatalf("compile before prune: %v", err)
	}
	pruned, removed := PruneDead(graph)
	if len(removed) != 3 {
		t.Fatalf("removed = %v, want three dead nodes", removed)
	}
	if len(graph.Nodes) != 20 {
		t.Fatalf("PruneDead mutated source graph: nodes = %d", len(graph.Nodes))
	}
	if len(pruned.Nodes) != 17 {
		t.Fatalf("pruned nodes = %d, want 17", len(pruned.Nodes))
	}
	after, err := CompileMaterial(pruned, "outA")
	if err != nil {
		t.Fatalf("compile after prune: %v", err)
	}
	prunedAnalysis := Analyze(pruned)
	if len(prunedAnalysis.Dead) != 0 {
		t.Fatalf("pruned graph still has dead nodes: %v", prunedAnalysis.Dead)
	}
	if out := prunedAnalysis.Output("outA"); out == nil || !out.Valid {
		t.Fatal("healthy output became invalid after pruning")
	}

	for y := 0; y < 13; y++ {
		for x := 0; x < 13; x++ {
			sample := Sample{U: float64(x) / 12, V: float64(y) / 12}
			a := before.Evaluate(sample).Signature()
			b := after.Evaluate(sample).Signature()
			if a != b {
				t.Fatalf("material changed at (%.2f,%.2f): %s != %s", sample.U, sample.V, a, b)
			}
		}
	}

	beforeImage := RenderMaterialImage(before, "valid", colGreen, 220)
	afterImage := RenderMaterialImage(after, "valid", colGreen, 220)
	if beforeImage.Bounds() != afterImage.Bounds() {
		t.Fatal("prune changed preview dimensions")
	}
	if delta := pixelDelta(beforeImage, afterImage); delta != 0 {
		t.Fatalf("prune changed %d preview pixels", delta)
	}
	if hashImage(beforeImage) != hashImage(afterImage) {
		t.Fatal("prune changed the rendered material hash")
	}
}

func TestErrorPreviewsAreNotBlank(t *testing.T) {
	cases := []struct {
		name   string
		mode   string
		accent RGBA
	}{
		{"cycle", "diagnostic-cycle", colRed},
		{"type", "diagnostic-type", colAmber},
	}
	hashes := make(map[string]string)
	for _, tc := range cases {
		img := RenderMaterialImage(nil, tc.mode, tc.accent, 260)
		stats := inspectImage(img, tc.accent)
		area := img.Bounds().Dx() * img.Bounds().Dy()
		if stats.NonBackground < area/6 {
			t.Errorf("%s preview is nearly blank: %d / %d non-background pixels",
				tc.name, stats.NonBackground, area)
		}
		if stats.Distinct < 40 {
			t.Errorf("%s preview has too little shading: %d distinct colors", tc.name, stats.Distinct)
		}
		if stats.Accent < area/30 {
			t.Errorf("%s preview lacks diagnostic accent: %d accent pixels", tc.name, stats.Accent)
		}
		hashes[tc.name] = hashImage(img)
	}
	if hashes["cycle"] == hashes["type"] {
		t.Fatal("cycle and type diagnostic previews should be visually distinct")
	}

	graph := demoGraph()
	program, err := CompileMaterial(graph, "outA")
	if err != nil {
		t.Fatal(err)
	}
	valid := RenderMaterialImage(program, "valid", colGreen, 260)
	validStats := inspectImage(valid, colGreen)
	if validStats.NonBackground < 260*260/6 || validStats.Distinct < 40 {
		t.Fatalf("valid material preview is not visibly rendered: %+v", validStats)
	}
	if hashImage(valid) == hashes["cycle"] {
		t.Fatal("valid and diagnostic previews unexpectedly match")
	}
}

func TestMissingRequiredInputBlocksOutput(t *testing.T) {
	graph := &Graph{
		Nodes: []*Node{
			makeNode("shader", "SHADER", "A", NodePrincipled, "", 0, 0),
			makeNode("out", "OUTPUT", "A", NodeOutput, "", 180, 0),
		},
		Outputs: []string{"out"},
	}
	graph.addEdge("shader", "BSDF", "out", "Surface")
	graph.index()
	analysis := Analyze(graph)
	out := analysis.Output("out")
	if out == nil || out.Valid || out.PreviewMode != "diagnostic-missing" {
		t.Fatalf("missing base color report = %+v, want diagnostic-missing", out)
	}
	if len(out.Missing) != 1 {
		t.Fatalf("missing inputs = %+v, want one required input", out.Missing)
	}
}
