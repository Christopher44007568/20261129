package engine

import (
	"image/color"
	"testing"
)

func TestBuildAuditClassifiesSlotsAndRecords(t *testing.T) {
	scene := NewDemoScene()
	audit := BuildAudit(scene)

	if got := len(audit.Instances); got != 5 {
		t.Fatalf("instances = %d, want 5", got)
	}
	if audit.HealthyCount != 1 || audit.MismatchCount != 8 {
		t.Fatalf("healthy=%d mismatch=%d, want 1 and 8",
			audit.HealthyCount, audit.MismatchCount)
	}

	wantStatus := map[int]SlotStatus{
		0: StatusHealthy,
		1: StatusMisbound,
		2: StatusMisbound,
		3: StatusMisbound,
		4: StatusOrphan,
		5: StatusUnused,
		6: StatusUnused,
		7: StatusUnused,
	}
	for _, row := range audit.Slots {
		if row.Status != wantStatus[row.Slot.ID] {
			t.Errorf("slot %d status = %q, want %q",
				row.Slot.ID, row.Status, wantStatus[row.Slot.ID])
		}
	}

	if len(audit.OrphanSlots) != 1 || audit.OrphanSlots[0] != 4 {
		t.Errorf("orphan slots = %v, want [4]", audit.OrphanSlots)
	}
	if len(audit.UnusedSlots) != 3 {
		t.Errorf("unused slots = %v, want 3 entries", audit.UnusedSlots)
	}

	// Every slot, including unused ones, must appear in the checklist.
	if len(audit.Slots) != len(scene.Slots) {
		t.Fatalf("checklist rows = %d, want %d", len(audit.Slots), len(scene.Slots))
	}

	// Record-level mapping: instance 1 must bind slot 0 instead of slot 1.
	for _, info := range audit.Instances {
		for _, ri := range info.Records {
			wantMismatch := ri.BoundSlot != ri.ExpectSlot
			if ri.Mismatch != wantMismatch {
				t.Errorf("record %d mismatch flag wrong", ri.Record.ID)
			}
		}
	}
}

func TestCorrectMappingEditIsIsolated(t *testing.T) {
	scene := NewDemoScene()
	audit := BuildAudit(scene)
	out := ProbeEdit(scene, audit, 2, 2, color.RGBA{0xFF, 0xD7, 0x00, 0xFF}, false)

	if !out.Isolated {
		t.Fatalf("correct mapping leaked to %v", out.BleedInstances)
	}
	if out.Diffs[2].Changed == 0 {
		t.Fatal("target instance did not change")
	}
	for id, diff := range out.Diffs {
		if id != 2 && diff.Changed != 0 {
			t.Errorf("instance %d changed %d pixels under correct mapping", id, diff.Changed)
		}
	}
}

func TestBuggyMappingEditBleedsToNeighbor(t *testing.T) {
	scene := NewDemoScene()
	audit := BuildAudit(scene)
	out := ProbeEdit(scene, audit, 2, 2, color.RGBA{0xFF, 0xD7, 0x00, 0xFF}, true)

	if out.Isolated {
		t.Fatal("buggy mapping incorrectly reported as isolated")
	}
	if len(out.BleedInstances) != 1 || out.BleedInstances[0] != 3 {
		t.Fatalf("bleed = %v, want [3]", out.BleedInstances)
	}
	if out.Diffs[3].Changed == 0 {
		t.Fatal("neighbor instance 3 was not repainted")
	}
}

func TestHeatmapDistinguishesHealthyAndMisbound(t *testing.T) {
	scene := NewDemoScene()
	audit := BuildAudit(scene)
	renderer := NewRenderer(scene, audit)
	_, stats := renderer.Heatmap(renderer.RenderCorrect(), renderer.RenderBuggy())

	if stats.Mean(0) != 0 || stats.ChangedFraction(0) != 0 {
		t.Fatalf("healthy instance 0 shows diff: mean=%f", stats.Mean(0))
	}
	for _, id := range []int{1, 2, 3, 4} {
		if stats.ChangedFraction(id) < 0.9 {
			t.Errorf("instance %d changed fraction = %f, want > 0.9",
				id, stats.ChangedFraction(id))
		}
	}
}

func TestWithSlotColorDoesNotMutateSource(t *testing.T) {
	scene := NewDemoScene()
	original := scene.Slots[2].Color
	_ = WithSlotColor(scene, 2, color.RGBA{1, 2, 3, 255})
	if scene.Slots[2].Color != original {
		t.Fatal("WithSlotColor mutated the source scene's slot table")
	}
}
