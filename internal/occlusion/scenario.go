package occlusion

// The fixture intentionally mimics a temporal occlusion audit: a camera looks
// away for several frames, then returns to a changed scene while old query
// results are still inside the legacy TTL.

const (
	revisionLegacy uint64 = 7468885847123990078
	revisionAway   uint64 = 14693914565674472106
	revisionReturn uint64 = 6731877207704086385
)

var (
	poseHome = Pose{
		Eye: Vec2{X: 0, Y: -2.6},
		Yaw: 0.4214192068878042,
		FOV: 1.3962634015954636,
		Far: 14,
	}
	poseAway = Pose{
		Eye: Vec2{X: 1.2, Y: 3.8},
		Yaw: -2.35,
		FOV: 1.3962634015954636,
		Far: 14,
	}
	poseReturn = Pose{
		Eye: Vec2{X: 0.35, Y: -2.45},
		Yaw: 0.4224723923857155,
		FOV: 1.3962634015954636,
		Far: 14,
	}
)

type SceneState struct {
	Frame        int
	Camera       Pose
	Revision     uint64
	CandidateIDs []string
	Visible      map[string]bool
	New          map[string]bool
}

func stateForFrame(frame int) SceneState {
	state := SceneState{
		Frame:    frame,
		Camera:   poseHome,
		Revision: revisionLegacy,
		Visible:  make(map[string]bool),
		New:      make(map[string]bool),
	}
	switch {
	case frame >= 8 && frame < 15:
		state.Camera = poseAway
		state.Revision = revisionAway
		return state
	case frame >= 15:
		state.Camera = poseReturn
		state.Revision = revisionReturn
	}

	state.CandidateIDs = []string{"OBJ-01", "OBJ-02", "OBJ-03", "OBJ-04", "OBJ-06"}
	if frame == 0 {
		for _, id := range state.CandidateIDs {
			state.New[id] = true
		}
	}
	if frame >= 15 {
		state.CandidateIDs = []string{"OBJ-01", "OBJ-02", "OBJ-03", "OBJ-04", "OBJ-05", "OBJ-06"}
		state.New["OBJ-05"] = frame == 15
	}

	if state.Camera.Equal(poseHome) {
		state.Visible["OBJ-01"] = true
		state.Visible["OBJ-06"] = true
	} else {
		state.Visible["OBJ-01"] = true
		state.Visible["OBJ-02"] = true
		state.Visible["OBJ-05"] = true
		state.Visible["OBJ-06"] = true
	}
	return state
}
