package engine

import "image/color"

// WithSlotColor returns a copy of the scene with one slot recolored. Nothing
// else is touched, so an edit can only reach an instance through a draw record
// that binds that slot.
func WithSlotColor(s Scene, slotID int, c color.RGBA) Scene {
	out := s
	out.Slots = append([]MaterialSlot(nil), s.Slots...)
	for i := range out.Slots {
		if out.Slots[i].ID == slotID {
			out.Slots[i].Color = c
		}
	}
	return out
}

// InstanceRegions returns the rectangles covered by one instance.
func InstanceRegions(s Scene, instanceID int) []Rect {
	ins, ok := s.instance(instanceID)
	if !ok {
		return nil
	}
	regions := make([]Rect, 0, len(ins.Records))
	for _, rid := range ins.Records {
		regions = append(regions, s.Records[rid].Region)
	}
	return regions
}

// RegionDiff summarizes how two frames differ over a set of rectangles.
type RegionDiff struct {
	Pixels    int
	Changed   int
	MeanDelta float64
}

// FractionChanged returns the share of pixels that differ.
func (d RegionDiff) FractionChanged() float64 {
	if d.Pixels == 0 {
		return 0
	}
	return float64(d.Changed) / float64(d.Pixels)
}

// rgbaReader is implemented by *image.RGBA and keeps CompareRegions testable.
type rgbaReader interface {
	RGBAAt(x, y int) color.RGBA
}

// CompareRegions compares two frames pixel by pixel over the given rectangles.
func CompareRegions(a, b rgbaReader, regions []Rect) RegionDiff {
	var d RegionDiff
	var sum float64
	for _, rc := range regions {
		for y := rc.Y0; y < rc.Y1; y++ {
			for x := rc.X0; x < rc.X1; x++ {
				dist := colorDistance(a.RGBAAt(x, y), b.RGBAAt(x, y))
				sum += dist
				d.Pixels++
				if dist > changeThreshold {
					d.Changed++
				}
			}
		}
	}
	if d.Pixels > 0 {
		d.MeanDelta = sum / float64(d.Pixels)
	}
	return d
}

// EditOutcome is the result of recoloring one slot, evaluated per instance.
type EditOutcome struct {
	EditedSlot     int
	TargetInstance int
	Diffs          map[int]RegionDiff
	Isolated       bool
	BleedInstances []int
}

// ProbeEdit recolors slotID and checks which instances actually change.
//
// buggy=false resolves each record through its instance's expected slot,
// proving the edit stays on the target instance. buggy=true uses the batch's
// submitted slot, demonstrating bleed into a neighbouring part.
func ProbeEdit(base Scene, audit Audit, slotID, targetInstance int,
	newColor color.RGBA, buggy bool) EditOutcome {
	edited := WithSlotColor(base, slotID, newColor)

	baseFrame := NewRenderer(base, audit).render(resolverFor(base, buggy))
	editFrame := NewRenderer(edited, audit).render(resolverFor(edited, buggy))

	out := EditOutcome{
		EditedSlot:     slotID,
		TargetInstance: targetInstance,
		Diffs:          map[int]RegionDiff{},
		Isolated:       true,
	}
	for _, ins := range base.Instances {
		diff := CompareRegions(baseFrame, editFrame, InstanceRegions(base, ins.ID))
		out.Diffs[ins.ID] = diff
		if ins.ID == targetInstance {
			if diff.Changed == 0 {
				out.Isolated = false
			}
			continue
		}
		if diff.Changed > 0 {
			out.Isolated = false
			out.BleedInstances = append(out.BleedInstances, ins.ID)
		}
	}
	return out
}

func resolverFor(s Scene, buggy bool) func(RecordInfo) color.RGBA {
	return func(ri RecordInfo) color.RGBA {
		slotID := ri.ExpectSlot
		if buggy {
			slotID = ri.BoundSlot
		}
		slot, ok := s.slot(slotID)
		if !ok {
			return canvasColor
		}
		return slot.Color
	}
}
