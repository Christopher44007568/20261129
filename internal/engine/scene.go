package engine

import "image/color"

const (
	partWidth    = 110
	partHeight   = 120
	recordsEach  = 2
	legendHeight = 30
)

// NewDemoScene builds the fixture used by the report.
//
// Five adjacent parts sit in a row. Each part owns two draw records. The
// render batch was reordered without rebuilding its material indices, so every
// record except the first binds the slot of its left neighbour (an off-by-one
// remap). Slot 4 therefore becomes an orphan that no record references, while
// slots 5-7 are authored but never assigned at all.
func NewDemoScene() Scene {
	colors := []color.RGBA{
		{0xD7, 0x26, 0x3D, 0xFF}, // 0 red
		{0xF4, 0x60, 0x36, 0xFF}, // 1 orange
		{0x2A, 0x9D, 0x8F, 0xFF}, // 2 teal
		{0x26, 0x46, 0x53, 0xFF}, // 3 dark slate
		{0xE9, 0xC4, 0x6A, 0xFF}, // 4 sand
		{0x83, 0x38, 0xEC, 0xFF}, // 5 violet (unused)
		{0x43, 0xAA, 0xED, 0xFF}, // 6 sky (unused)
		{0x90, 0xBE, 0x6D, 0xFF}, // 7 green (unused)
	}
	names := []string{
		"front-cover", "rear-cover", "battery-door",
		"side-bracket", "top-rail", "spare-metal",
		"spare-rubber", "spare-decal",
	}

	slots := make([]MaterialSlot, len(colors))
	for i, c := range colors {
		assigned := i
		if i >= 5 {
			assigned = -1
		}
		slots[i] = MaterialSlot{ID: i, Name: names[i], Color: c, Assigned: assigned}
	}

	const instances = 5
	scene := Scene{
		Slots:     slots,
		Width:     instances * partWidth,
		Height:    partHeight + legendHeight,
		Instances: make([]Instance, 0, instances),
		Records:   make([]DrawRecord, 0, instances*recordsEach),
	}

	recordID := 0
	for i := 0; i < instances; i++ {
		ins := Instance{ID: i, Name: names[i], ExpectSlot: i}
		x0 := i * partWidth
		for r := 0; r < recordsEach; r++ {
			y0 := r * (partHeight / recordsEach)
			// Correct batch would submit slot i. The reordered batch submits
			// the neighbour's slot; instance 0 happens to stay correct.
			submitted := i
			if i > 0 {
				submitted = i - 1
			}
			scene.Records = append(scene.Records, DrawRecord{
				ID:            recordID,
				InstanceID:    i,
				SubmittedSlot: submitted,
				Region: Rect{
					X0: x0,
					Y0: y0,
					X1: x0 + partWidth,
					Y1: y0 + partHeight/recordsEach,
				},
			})
			ins.Records = append(ins.Records, recordID)
			recordID++
		}
		scene.Instances = append(scene.Instances, ins)
	}
	return scene
}
