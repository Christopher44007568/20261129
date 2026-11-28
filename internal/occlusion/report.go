package occlusion

import (
	"encoding/json"
	"os"
	"sort"
)

type ObjectError struct {
	ObjectID string `json:"objectId"`
	Count    int    `json:"count"`
	Frames   []int  `json:"frames"`
}

type Summary struct {
	SafeFalseCullCount      int            `json:"safeFalseCullCount"`
	NaiveFalseCullCount     int            `json:"naiveFalseCullCount"`
	NaiveFalseCullCountByID map[string]int `json:"naiveFalseCullCountByObjectId"`
	SafeFalseCullCountByID  map[string]int `json:"safeFalseCullCountByObjectId"`
	NaiveFalseCullErrors    []ObjectError  `json:"naiveFalseCullErrors"`
	SafeFalseCullErrors     []ObjectError  `json:"safeFalseCullErrors"`
}

type Report struct {
	Config  Config  `json:"config"`
	Frames  []Frame `json:"frames"`
	Summary Summary `json:"summary"`
}

func WriteReport(path string, run Run) error {
	data, err := json.MarshalIndent(run.Report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

type errorTracker struct {
	counts map[string]int
	frames map[string][]int
}

func newErrorTracker() *errorTracker {
	return &errorTracker{
		counts: make(map[string]int),
		frames: make(map[string][]int),
	}
}

func (t *errorTracker) add(objectID string, frame int) {
	t.counts[objectID]++
	t.frames[objectID] = append(t.frames[objectID], frame)
}

func (t *errorTracker) list() []ObjectError {
	ids := make([]string, 0, len(t.counts))
	for id := range t.counts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]ObjectError, 0, len(ids))
	for _, id := range ids {
		out = append(out, ObjectError{
			ObjectID: id,
			Count:    t.counts[id],
			Frames:   append([]int(nil), t.frames[id]...),
		})
	}
	return out
}
