package report

import (
	"encoding/json"
	"io"

	"partmap/internal/engine"
)

type slotJSON struct {
	ID           int    `json:"slotId"`
	AssignedTo   int    `json:"assignedToInstance"`
	ReferencedBy []int  `json:"referencedByRecords"`
	Status       string `json:"status"`
}

type recordJSON struct {
	ID           int  `json:"recordId"`
	InstanceID   int  `json:"instanceId"`
	ExpectedSlot int  `json:"expectedSlot"`
	BoundSlot    int  `json:"boundSlot"`
	Mismatch     bool `json:"mismatch"`
}

type instanceJSON struct {
	ID              int     `json:"instanceId"`
	ExpectedSlot    int     `json:"expectedSlot"`
	MeanDistance    float64 `json:"meanDistance"`
	ChangedFraction float64 `json:"changedFraction"`
	Healthy         bool    `json:"healthy"`
}

type probeJSON struct {
	EditedSlot      int             `json:"editedSlot"`
	TargetInstance  int             `json:"targetInstance"`
	Isolated        bool            `json:"isolated"`
	BleedInstances  []int           `json:"bleedInstances"`
	ChangedFraction map[int]float64 `json:"changedFractionByInstance"`
}

type summary struct {
	HealthyInstances int            `json:"healthyInstances"`
	MisboundRecords  int            `json:"mismatchedRecords"`
	OrphanSlots      []int          `json:"orphanSlots"`
	UnusedSlots      []int          `json:"unusedSlots"`
	Slots            []slotJSON     `json:"slots"`
	Records          []recordJSON   `json:"records"`
	Instances        []instanceJSON `json:"instances"`
	CorrectProbe     probeJSON      `json:"correctMappingProbe"`
	BuggyProbe       probeJSON      `json:"buggyMappingProbe"`
}

// WriteJSON emits a machine-readable version of the audit and probes.
func WriteJSON(w io.Writer, a engine.Audit, heat engine.HeatStats,
	correctProbe, buggyProbe engine.EditOutcome) error {
	out := summary{
		HealthyInstances: a.HealthyCount,
		MisboundRecords:  a.MismatchCount,
		OrphanSlots:      a.OrphanSlots,
		UnusedSlots:      a.UnusedSlots,
	}
	for _, row := range a.Slots {
		refs := row.ReferencedBy
		if refs == nil {
			refs = []int{}
		}
		out.Slots = append(out.Slots, slotJSON{
			ID: row.Slot.ID, AssignedTo: row.Assigned,
			ReferencedBy: refs, Status: string(row.Status),
		})
	}
	for _, info := range a.Instances {
		for _, ri := range info.Records {
			out.Records = append(out.Records, recordJSON{
				ID: ri.Record.ID, InstanceID: ri.Record.InstanceID,
				ExpectedSlot: ri.ExpectSlot, BoundSlot: ri.BoundSlot,
				Mismatch: ri.Mismatch,
			})
		}
		out.Instances = append(out.Instances, instanceJSON{
			ID: info.Instance.ID, ExpectedSlot: info.ExpectSlot,
			MeanDistance:    heat.Mean(info.Instance.ID),
			ChangedFraction: heat.ChangedFraction(info.Instance.ID),
			Healthy:         info.Healthy,
		})
	}
	out.CorrectProbe = toProbeJSON(correctProbe)
	out.BuggyProbe = toProbeJSON(buggyProbe)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func toProbeJSON(p engine.EditOutcome) probeJSON {
	bleed := p.BleedInstances
	if bleed == nil {
		bleed = []int{}
	}
	frac := map[int]float64{}
	for id, d := range p.Diffs {
		frac[id] = d.FractionChanged()
	}
	return probeJSON{
		EditedSlot: p.EditedSlot, TargetInstance: p.TargetInstance,
		Isolated: p.Isolated, BleedInstances: bleed,
		ChangedFraction: frac,
	}
}
