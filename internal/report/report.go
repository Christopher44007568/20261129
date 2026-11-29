package report

import (
	"fmt"
	"io"
	"strings"

	"partmap/internal/engine"
)

// WriteMarkdown writes the full inspection report. Every material slot is
// listed, including orphan and fully unused ones.
func WriteMarkdown(w io.Writer, a engine.Audit, heat engine.HeatStats,
	correctProbe, buggyProbe engine.EditOutcome, pngs map[string]string) {
	fmt.Fprintln(w, "# Material Slot / Instance / Draw-Record Mapping Report")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "- instances: %d (healthy %d, misbound %d)\n",
		len(a.Instances), a.HealthyCount, len(a.Instances)-a.HealthyCount)
	fmt.Fprintf(w, "- mismatched draw records: %d\n", a.MismatchCount)
	fmt.Fprintf(w, "- orphan slots (assigned but never submitted): %v\n", a.OrphanSlots)
	fmt.Fprintf(w, "- unused slots (no assignment, no record): %v\n", a.UnusedSlots)
	fmt.Fprintln(w)

	writeSlotTable(w, a)
	writeRecordTable(w, a)
	writeInstanceTable(w, a, heat)
	writeProbeTable(w, "correct mapping", correctProbe)
	writeProbeTable(w, "buggy submitted-slot mapping", buggyProbe)
	writeImageList(w, pngs)
}

func writeSlotTable(w io.Writer, a engine.Audit) {
	fmt.Fprintln(w, "## Material slot checklist")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| slot | name | color (hex) | assigned to instance | referenced by records | status |")
	fmt.Fprintln(w, "| ---: | :--- | :--- | ---: | :--- | :--- |")
	for _, row := range a.Slots {
		assigned := "-"
		if row.Assigned >= 0 {
			assigned = fmt.Sprintf("%d", row.Assigned)
		}
		refs := "-"
		if len(row.ReferencedBy) > 0 {
			parts := make([]string, len(row.ReferencedBy))
			for i, id := range row.ReferencedBy {
				parts[i] = fmt.Sprintf("r%d", id)
			}
			refs = strings.Join(parts, ", ")
		}
		fmt.Fprintf(w, "| %d | %s | %s | %s | %s | %s |\n",
			row.Slot.ID, row.Slot.Name, hexColor(row.Slot.Color),
			assigned, refs, row.Status)
	}
	fmt.Fprintln(w)
}

func writeRecordTable(w io.Writer, a engine.Audit) {
	fmt.Fprintln(w, "## Draw-record mapping")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| record | instance | expected slot | bound slot | result |")
	fmt.Fprintln(w, "| ---: | ---: | ---: | ---: | :--- |")
	for _, info := range a.Instances {
		for _, ri := range info.Records {
			result := "ok"
			if ri.Mismatch {
				result = "MISMATCH"
			}
			fmt.Fprintf(w, "| r%d | %d | %d | %d | %s |\n",
				ri.Record.ID, ri.Record.InstanceID,
				ri.ExpectSlot, ri.BoundSlot, result)
		}
	}
	fmt.Fprintln(w)
}
