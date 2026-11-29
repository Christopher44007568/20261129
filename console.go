package main

import (
	"fmt"

	"partmap/internal/engine"
)

func printConsole(a engine.Audit, correctProbe, buggyProbe engine.EditOutcome,
	mdPath, jsonPath, outDir string) {
	fmt.Println("material mapping audit")
	fmt.Printf("  instances=%d healthy=%d mismatched_records=%d\n",
		len(a.Instances), a.HealthyCount, a.MismatchCount)
	fmt.Printf("  orphan_slots=%v unused_slots=%v\n", a.OrphanSlots, a.UnusedSlots)

	for _, row := range a.Slots {
		fmt.Printf("  slot %d: %s refs=%v\n", row.Slot.ID, row.Status, row.ReferencedBy)
	}

	fmt.Printf("edit slot %d (correct mapping): isolated=%t bleed=%v\n",
		correctProbe.EditedSlot, correctProbe.Isolated, correctProbe.BleedInstances)
	fmt.Printf("edit slot %d (buggy mapping):   isolated=%t bleed=%v\n",
		buggyProbe.EditedSlot, buggyProbe.Isolated, buggyProbe.BleedInstances)

	fmt.Println("artifacts written to", outDir)
	fmt.Println("  markdown:", mdPath)
	fmt.Println("  json:    ", jsonPath)
}
