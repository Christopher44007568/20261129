package engine

import "image/color"

// MaterialSlot is a slot in the material table. A slot can be referenced by
// many draw records, or by none at all (unused slot).
type MaterialSlot struct {
	ID       int
	Name     string
	Color    color.RGBA
	Assigned int // instance this slot belongs to in the authored scene; -1 if none
}

// DrawRecord is one recorded draw call of an instance. Every record carries
// the material slot the batch decided to bind. When the batch was sorted or
// compacted without remapping the slot IDs, that field stops matching the
// instance the record actually paints.
type DrawRecord struct {
	ID            int
	InstanceID    int
	SubmittedSlot int // slot bound by the (possibly wrong) render batch
	Region        Rect
}

// Rect describes the pixel region a draw record paints.
type Rect struct {
	X0, Y0, X1, Y1 int
}

// Instance is one part in the scene, made of one or more draw records.
type Instance struct {
	ID         int
	Name       string
	ExpectSlot int // material slot the part was authored with
	Records    []int
}

// Scene bundles every input needed to validate slot/instance/record mapping.
type Scene struct {
	Slots     []MaterialSlot
	Instances []Instance
	Records   []DrawRecord
	Width     int
	Height    int
}

func (r Rect) contains(x, y int) bool {
	return x >= r.X0 && x < r.X1 && y >= r.Y0 && y < r.Y1
}

func (s Scene) slot(id int) (MaterialSlot, bool) {
	for _, slot := range s.Slots {
		if slot.ID == id {
			return slot, true
		}
	}
	return MaterialSlot{}, false
}

func (s Scene) instance(id int) (Instance, bool) {
	for _, ins := range s.Instances {
		if ins.ID == id {
			return ins, true
		}
	}
	return Instance{}, false
}
