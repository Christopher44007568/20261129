package engine

// RecordInfo is the resolved view of one draw record.
type RecordInfo struct {
	Record     DrawRecord
	ExpectSlot int
	BoundSlot  int
	Mismatch   bool
}

// InstanceInfo is the resolved view of one part instance.
type InstanceInfo struct {
	Instance   Instance
	ExpectSlot int
	BoundSlots []int
	Healthy    bool
	Records    []RecordInfo
}

// SlotInfo is the inspection-table row for one material slot.
type SlotInfo struct {
	Slot         MaterialSlot
	Assigned     int
	ReferencedBy []int // record IDs that bind this slot
	Status       SlotStatus
}

// SlotStatus classifies how a slot participates in the frame.
type SlotStatus string

const (
	StatusHealthy  SlotStatus = "healthy"
	StatusMisbound SlotStatus = "misbound" // bound by records of another instance
	StatusOrphan   SlotStatus = "orphan"   // assigned to an instance but never submitted
	StatusUnused   SlotStatus = "unused"   // no instance assigned and no record
)

// Audit is the fully resolved slot/instance/record mapping.
type Audit struct {
	Scene         Scene
	Instances     []InstanceInfo
	Slots         []SlotInfo
	HealthyCount  int
	MismatchCount int
	OrphanSlots   []int
	UnusedSlots   []int
}

// BuildAudit resolves every draw record against its instance's expected slot
// and classifies every material slot, including the ones never used.
func BuildAudit(s Scene) Audit {
	audit := Audit{Scene: s}

	refBySlot := map[int][]int{}
	for _, rec := range s.Records {
		refBySlot[rec.SubmittedSlot] = append(refBySlot[rec.SubmittedSlot], rec.ID)
	}

	for _, ins := range s.Instances {
		info := InstanceInfo{
			Instance:   ins,
			ExpectSlot: ins.ExpectSlot,
			Healthy:    true,
		}
		for _, rid := range ins.Records {
			rec := s.Records[rid]
			ri := RecordInfo{
				Record:     rec,
				ExpectSlot: ins.ExpectSlot,
				BoundSlot:  rec.SubmittedSlot,
				Mismatch:   rec.SubmittedSlot != ins.ExpectSlot,
			}
			if ri.Mismatch {
				info.Healthy = false
				audit.MismatchCount++
			}
			info.BoundSlots = append(info.BoundSlots, rec.SubmittedSlot)
			info.Records = append(info.Records, ri)
		}
		if info.Healthy {
			audit.HealthyCount++
		}
		audit.Instances = append(audit.Instances, info)
	}

	assignedSlots := map[int]bool{}
	for _, ins := range s.Instances {
		assignedSlots[ins.ExpectSlot] = true
	}

	for _, slot := range s.Slots {
		row := SlotInfo{
			Slot:         slot,
			Assigned:     slot.Assigned,
			ReferencedBy: append([]int(nil), refBySlot[slot.ID]...),
		}
		switch {
		case len(row.ReferencedBy) > 0 && boundOnlyByForeignRecords(s, slot.ID):
			row.Status = StatusMisbound
		case assignedSlots[slot.ID] && len(row.ReferencedBy) == 0:
			row.Status = StatusOrphan
			audit.OrphanSlots = append(audit.OrphanSlots, slot.ID)
		case !assignedSlots[slot.ID] && len(row.ReferencedBy) == 0:
			row.Status = StatusUnused
			audit.UnusedSlots = append(audit.UnusedSlots, slot.ID)
		default:
			row.Status = StatusHealthy
		}
		audit.Slots = append(audit.Slots, row)
	}
	return audit
}

// boundOnlyByForeignRecords reports whether every record binding slotID belongs
// to an instance whose expected slot is different.
func boundOnlyByForeignRecords(s Scene, slotID int) bool {
	foreign := false
	for _, rec := range s.Records {
		if rec.SubmittedSlot != slotID {
			continue
		}
		if ins, ok := s.instance(rec.InstanceID); ok && ins.ExpectSlot == slotID {
			return false
		}
		foreign = true
	}
	return foreign
}

// InstanceAt returns the instance whose region contains the pixel, if any.
func (s Scene) InstanceAt(x, y int) (int, bool) {
	for _, ins := range s.Instances {
		for _, rid := range ins.Records {
			if s.Records[rid].Region.contains(x, y) {
				return ins.ID, true
			}
		}
	}
	return 0, false
}
