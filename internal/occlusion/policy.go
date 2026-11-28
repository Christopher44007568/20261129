package occlusion

type Evaluation struct {
	Safe  Candidate
	Naive Candidate
}

type Policy struct {
	Latency         int
	NaiveHistoryTTL int
}

func (p Policy) Evaluate(frame int, pose Pose, revision uint64, objectID string,
	result Query, hasResult bool, inFlight bool, truthVisible, newObject bool) Evaluation {

	safe := Candidate{
		ObjectID:     objectID,
		Render:       true,
		Pending:      inFlight,
		NewObject:    newObject,
		QueryAge:     -1,
		QueryFrame:   -1,
		TruthVisible: truthVisible,
	}
	naive := safe

	if hasResult {
		age := frame - result.IssuedFrame
		safe.QueryAge = age
		safe.QueryFrame = result.IssuedFrame
		naive.QueryAge = age
		naive.QueryFrame = result.IssuedFrame
		if age > 2*p.Latency {
			safe.StaleReasons = append(safe.StaleReasons, ReasonExpired)
		}
		if !result.Pose.Equal(pose) {
			safe.StaleReasons = append(safe.StaleReasons, ReasonPoseChanged)
		}
		if result.SceneRevision != revision {
			safe.StaleReasons = append(safe.StaleReasons, ReasonSceneChanged)
		}
		safe.Stale = len(safe.StaleReasons) > 0
	}

	switch {
	case hasResult && safe.Stale:
		safe.Status = StatusPassStale
		safe.Cull = false
	case hasResult && result.Visible:
		safe.Status = StatusPassVisible
		safe.Cull = false
	case hasResult:
		safe.Status = StatusCullFreshHidden
		safe.Render = false
		safe.Cull = true
	case newObject:
		safe.Status = StatusPassNewObject
	case !hasResult:
		safe.Status = StatusPassPending
	}

	naive.Render = true
	naive.Cull = false
	switch {
	case hasResult && naive.QueryAge <= p.NaiveHistoryTTL && result.Visible:
		naive.Status = "pass_history_visible"
	case hasResult && naive.QueryAge <= p.NaiveHistoryTTL:
		naive.Status = "cull_history_occluded"
		naive.Render = false
		naive.Cull = true
	case newObject:
		naive.Status = "pass_no_result"
	default:
		naive.Status = "pass_no_result"
	}
	naive.NaiveCull = naive.Cull
	naive.NaiveStatus = naive.Status
	safe.NaiveCull = naive.Cull
	safe.NaiveStatus = naive.Status

	return Evaluation{Safe: safe, Naive: naive}
}
