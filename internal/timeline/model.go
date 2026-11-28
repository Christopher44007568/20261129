package timeline

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"sort"
)

// Viewport is the only place where world time becomes screen space. Layout,
// labels and cursors all call Project so a zoom cannot leave the cursor on a
// cached pixel coordinate.
type Viewport struct {
	TimeStart float64
	TimeEnd   float64
	X0        float64
	X1        float64
}

func (v Viewport) Validate() error {
	if !isFinite(v.TimeStart) || !isFinite(v.TimeEnd) || v.TimeEnd <= v.TimeStart {
		return errors.New("viewport time range is invalid")
	}
	if !isFinite(v.X0) || !isFinite(v.X1) || v.X1 <= v.X0 {
		return errors.New("viewport pixel range is invalid")
	}
	return nil
}

// Project maps a world-time coordinate onto the current screen viewport.
func (v Viewport) Project(worldTime float64) float64 {
	t := (worldTime - v.TimeStart) / (v.TimeEnd - v.TimeStart)
	return lerp(v.X0, v.X1, t)
}

// Unproject is the inverse of Project, used by zoom tests and hit testing.
func (v Viewport) Unproject(screenX float64) float64 {
	t := (screenX - v.X0) / (v.X1 - v.X0)
	return lerp(v.TimeStart, v.TimeEnd, t)
}

func (v Viewport) Zoom() float64 {
	return (v.X1 - v.X0) / (v.TimeEnd - v.TimeStart)
}

type Timeline struct {
	ID    string
	Name  string
	Color color.RGBA
}

type Event struct {
	ID         string
	TimelineID string
	Label      string
	WorldTime  float64
	Priority   int
	Focus      bool
}

type Scene struct {
	Timelines []Timeline
	Events    []Event
}

func (s Scene) Validate() error {
	if len(s.Timelines) == 0 {
		return errors.New("scene has no timelines")
	}
	seenTimeline := make(map[string]bool, len(s.Timelines))
	for i, tl := range s.Timelines {
		if tl.ID == "" {
			return fmt.Errorf("timeline %d has no id", i)
		}
		if seenTimeline[tl.ID] {
			return fmt.Errorf("duplicate timeline id %q", tl.ID)
		}
		seenTimeline[tl.ID] = true
	}
	seenEvent := make(map[string]bool, len(s.Events))
	for i, ev := range s.Events {
		if ev.ID == "" {
			return fmt.Errorf("event %d has no id", i)
		}
		if seenEvent[ev.ID] {
			return fmt.Errorf("duplicate event id %q", ev.ID)
		}
		seenEvent[ev.ID] = true
		if !seenTimeline[ev.TimelineID] {
			return fmt.Errorf("event %q references unknown timeline %q", ev.ID, ev.TimelineID)
		}
		if !isFinite(ev.WorldTime) {
			return fmt.Errorf("event %q has non-finite world time", ev.ID)
		}
		if ev.Label == "" {
			return fmt.Errorf("event %q has no label", ev.ID)
		}
	}
	return nil
}

func (s Scene) EventByID(id string) (Event, bool) {
	for _, ev := range s.Events {
		if ev.ID == id {
			return ev, true
		}
	}
	return Event{}, false
}

func (s Scene) FocusEvent() (Event, bool) {
	for _, ev := range s.Events {
		if ev.Focus {
			return ev, true
		}
	}
	return Event{}, false
}

func (s Scene) TimelineByID(id string) (Timeline, bool) {
	for _, tl := range s.Timelines {
		if tl.ID == id {
			return tl, true
		}
	}
	return Timeline{}, false
}

func (s Scene) TimelineIndex(id string) int {
	for i, tl := range s.Timelines {
		if tl.ID == id {
			return i
		}
	}
	return -1
}

func (s Scene) SortedEvents() []Event {
	out := append([]Event(nil), s.Events...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].WorldTime != out[j].WorldTime {
			return out[i].WorldTime < out[j].WorldTime
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
