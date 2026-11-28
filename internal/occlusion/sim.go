package occlusion

func Simulate(config Config) Run {
	manager := NewQueryManager(config.LatencyFrames)
	policy := Policy{
		Latency:         config.LatencyFrames,
		NaiveHistoryTTL: config.NaiveHistoryTTL,
	}
	run := Run{Config: config}
	safeErrors := newErrorTracker()
	naiveErrors := newErrorTracker()

	for frameIndex := 0; frameIndex < config.TotalFrames; frameIndex++ {
		completed := manager.Complete(frameIndex)
		scene := stateForFrame(frameIndex)
		record := Frame{
			Frame:            frameIndex,
			Camera:           scene.Camera,
			SceneRevision:    scene.Revision,
			CompletedQueries: completed,
		}

		for _, objectID := range scene.CandidateIDs {
			result, hasResult := manager.Latest(objectID)
			evaluation := policy.Evaluate(
				frameIndex,
				scene.Camera,
				scene.Revision,
				objectID,
				result,
				hasResult,
				manager.InFlight(objectID),
				scene.Visible[objectID],
				scene.New[objectID],
			)
			safe := evaluation.Safe
			record.Candidates = append(record.Candidates, safe)

			switch {
			case safe.Render:
				record.PassedObjectIDs = append(record.PassedObjectIDs, objectID)
			case safe.Cull:
				record.CulledObjectIDs = append(record.CulledObjectIDs, objectID)
			}
			if safe.Stale {
				record.StaleObjectIDs = append(record.StaleObjectIDs, objectID)
			}
			if safe.NewObject {
				record.NewObjectIDs = append(record.NewObjectIDs, objectID)
			}
			if safe.Cull && safe.TruthVisible {
				record.SafeFalseCullIDs = append(record.SafeFalseCullIDs, objectID)
				safeErrors.add(objectID, frameIndex)
			}
			if evaluation.Naive.Cull && safe.TruthVisible {
				record.NaiveFalseCullIDs = append(record.NaiveFalseCullIDs, objectID)
				naiveErrors.add(objectID, frameIndex)
			}
		}

		// Query objects that are currently in the candidate set and have no
		// in-flight request. The visibility is sampled at issue time.
		for _, objectID := range scene.CandidateIDs {
			if manager.InFlight(objectID) {
				continue
			}
			manager.Issue(frameIndex, objectID, scene.Camera, scene.Revision, scene.Visible[objectID])
		}
		for i := range record.Candidates {
			record.Candidates[i].Pending = manager.InFlight(record.Candidates[i].ObjectID)
			if record.Candidates[i].Pending {
				record.PendingObjectIDs = append(record.PendingObjectIDs, record.Candidates[i].ObjectID)
			}
		}

		run.Frames = append(run.Frames, record)
	}

	run.Report = Report{
		Config: config,
		Frames: run.Frames,
		Summary: Summary{
			SafeFalseCullCount:      safeErrors.total(),
			NaiveFalseCullCount:     naiveErrors.total(),
			NaiveFalseCullCountByID: naiveErrors.counts,
			SafeFalseCullCountByID:  safeErrors.counts,
			NaiveFalseCullErrors:    naiveErrors.list(),
			SafeFalseCullErrors:     safeErrors.list(),
		},
	}
	return run
}

func (t *errorTracker) total() int {
	total := 0
	for _, count := range t.counts {
		total += count
	}
	return total
}
