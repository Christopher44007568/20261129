package occlusion

import "testing"

func TestQueryLatencyAndSnapshot(t *testing.T) {
	manager := NewQueryManager(3)
	pose := Pose{Eye: Vec2{X: 1, Y: 2}, Yaw: 0.5, FOV: 1, Far: 10}
	manager.Issue(4, "OBJ-A", pose, 99, true)

	if got := manager.Complete(6); len(got) != 0 {
		t.Fatalf("query completed early: %+v", got)
	}
	got := manager.Complete(7)
	if len(got) != 1 {
		t.Fatalf("got %d completed queries, want 1", len(got))
	}
	if got[0].IssuedFrame != 4 || got[0].AvailableFrame != 7 || !got[0].Visible {
		t.Fatalf("unexpected completed query: %+v", got[0])
	}
	cached, ok := manager.Latest("OBJ-A")
	if !ok || cached.Pose != pose || cached.SceneRevision != 99 {
		t.Fatalf("snapshot was not retained: %+v", cached)
	}
}

func TestPolicyConservativeForStaleAndNewObjects(t *testing.T) {
	policy := Policy{Latency: 3, NaiveHistoryTTL: 12}
	old := Query{
		ObjectID:       "OBJ-02",
		IssuedFrame:    6,
		AvailableFrame: 9,
		Pose:           poseHome,
		SceneRevision:  revisionLegacy,
		Visible:        false,
	}
	stale := policy.Evaluate(15, poseReturn, revisionReturn, "OBJ-02", old, true, true, true, false)
	if !stale.Safe.Stale || !stale.Safe.Render || stale.Safe.Cull {
		t.Fatalf("stale result must pass conservatively: %+v", stale.Safe)
	}
	if len(stale.Safe.StaleReasons) != 3 {
		t.Fatalf("stale reasons = %v, want expiry, pose and scene changes", stale.Safe.StaleReasons)
	}
	if !stale.Naive.Cull {
		t.Fatalf("legacy policy should expose the false-cull bug: %+v", stale.Naive)
	}

	freshHidden := old
	freshHidden.IssuedFrame = 15
	freshHidden.AvailableFrame = 18
	freshHidden.Pose = poseReturn
	freshHidden.SceneRevision = revisionReturn
	fresh := policy.Evaluate(18, poseReturn, revisionReturn, "OBJ-03", freshHidden, true, true, false, false)
	if fresh.Safe.Status != StatusCullFreshHidden || fresh.Safe.Render || !fresh.Safe.Cull {
		t.Fatalf("fresh hidden result should cull: %+v", fresh.Safe)
	}

	spawned := policy.Evaluate(15, poseReturn, revisionReturn, "OBJ-05", Query{}, false, true, true, true)
	if spawned.Safe.Status != StatusPassNewObject || !spawned.Safe.Render {
		t.Fatalf("new object must render without waiting: %+v", spawned.Safe)
	}
}

func TestSimulationAttributesFalseCullsToObjectID(t *testing.T) {
	run := Simulate(DefaultConfig())
	if got := run.Report.Summary.SafeFalseCullCount; got != 0 {
		t.Fatalf("safe false culls = %d, want 0", got)
	}
	if got := run.Report.Summary.NaiveFalseCullCount; got != 3 {
		t.Fatalf("legacy false culls = %d, want 3", got)
	}
	if got := run.Report.Summary.NaiveFalseCullCountByID["OBJ-02"]; got != 3 {
		t.Fatalf("OBJ-02 error count = %d, want 3", got)
	}
	if len(run.Report.Summary.NaiveFalseCullErrors) != 1 {
		t.Fatalf("expected one attributed error group: %+v", run.Report.Summary.NaiveFalseCullErrors)
	}
	err := run.Report.Summary.NaiveFalseCullErrors[0]
	if err.ObjectID != "OBJ-02" || len(err.Frames) != 3 {
		t.Fatalf("unexpected attribution: %+v", err)
	}

	frame15 := run.Frames[15]
	if len(frame15.NewObjectIDs) != 1 || frame15.NewObjectIDs[0] != "OBJ-05" {
		t.Fatalf("new object was delayed: %+v", frame15.NewObjectIDs)
	}
	for _, candidate := range frame15.Candidates {
		if candidate.ObjectID == "OBJ-05" && (!candidate.Render || candidate.Status != StatusPassNewObject) {
			t.Fatalf("new object not rendered immediately: %+v", candidate)
		}
	}
}
