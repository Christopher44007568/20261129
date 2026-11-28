package render

import (
	"fmt"
	"image/color"
	"path/filepath"

	"occlusionaudit/internal/occlusion"
)

func WriteArtifacts(dir string, run occlusion.Run) error {
	if len(run.Frames) == 0 {
		return fmt.Errorf("no frames to render")
	}
	keyFrame := run.Config.KeyFrame
	if keyFrame < 0 || keyFrame >= len(run.Frames) {
		keyFrame = len(run.Frames) - 1
	}
	bugFrame := run.Config.BugDemoFrame
	if bugFrame < 0 || bugFrame >= len(run.Frames) {
		bugFrame = keyFrame
	}
	newFrame := firstNewObjectFrame(run)

	artifacts := []struct {
		name  string
		image *Canvas
	}{
		{"candidates.png", renderCandidates(run, keyFrame)},
		{"passed.png", renderPassed(run, keyFrame)},
		{"naive_empty_box.png", renderNaiveEmpty(run, bugFrame)},
		{"false_culled.png", renderFalseCulled(run, bugFrame)},
		{"new_object_frame.png", renderNewObject(run, newFrame)},
		{"final.png", renderFinal(run, keyFrame)},
		{"occlusion_dashboard.png", renderDashboard(run, bugFrame)},
	}
	for _, artifact := range artifacts {
		if err := artifact.image.SavePNG(filepath.Join(dir, artifact.name)); err != nil {
			return fmt.Errorf("write %s: %w", artifact.name, err)
		}
	}
	return nil
}

func baseFrame(run occlusion.Run, frameIndex int, title, subtitle string) (*Canvas, occlusion.Frame) {
	canvas := NewCanvas(1200, 720)
	frame := run.Frames[frameIndex]
	drawBackdrop(canvas)
	drawHeader(canvas, title, subtitle, fmt.Sprintf("FRAME %02d", frame.Frame))
	return canvas, frame
}

func frameCounts(run occlusion.Run, frame occlusion.Frame) string {
	return fmt.Sprintf("F%02d  CANDIDATES %d  PASS %d  CULL %d  STALE %d  FIX LATENCY: %dF",
		frame.Frame,
		len(frame.Candidates),
		len(frame.PassedObjectIDs),
		len(frame.CulledObjectIDs),
		len(frame.StaleObjectIDs),
		run.Config.LatencyFrames,
	)
}

func renderCandidates(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "CANDIDATES / CURRENT FRAME",
		"EVERY CANDIDATE GETS A CONSERVATIVE DECISION")
	candidates := candidateIndex(frame)
	ids := make([]string, 0, len(frame.Candidates))
	for _, candidate := range frame.Candidates {
		ids = append(ids, candidate.ObjectID)
	}
	drawScene(canvas, ids, nil)
	for _, objectID := range ids {
		object, _ := objectByID(objectID)
		candidate := candidates[objectID]
		col, label := decisionLabel(candidate)
		drawCornerOverlay(canvas, object, objectID+" "+label, col)
	}
	drawFooter(canvas, frameCounts(run, frame), "")
	return canvas
}

func renderPassed(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "PASSED / CONSERVATIVE RENDER",
		"PENDING AND STALE OBJECTS ARE DRAWN, NOT CULLED")
	drawScene(canvas, frame.PassedObjectIDs, nil)
	for _, objectID := range frame.PassedObjectIDs {
		object, _ := objectByID(objectID)
		drawCornerOverlay(canvas, object, objectID+" PASS", colPass)
	}
	drawFooter(canvas, frameCounts(run, frame), "")
	return canvas
}

func renderNewObject(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "NEW OBJECT / FIRST FRAME",
		"SPAWNED OBJECT RENDERS IMMEDIATELY / QUERY STILL IN FLIGHT")
	candidates := candidateIndex(frame)
	ids := make([]string, 0, len(frame.Candidates))
	for _, candidate := range frame.Candidates {
		ids = append(ids, candidate.ObjectID)
	}
	drawScene(canvas, ids, nil)
	for _, objectID := range ids {
		object, _ := objectByID(objectID)
		candidate := candidates[objectID]
		col, label := decisionLabel(candidate)
		drawCornerOverlay(canvas, object, objectID+" "+label, col)
	}
	newID := ""
	if len(frame.NewObjectIDs) > 0 {
		newID = frame.NewObjectIDs[0]
	}
	drawFooter(canvas, frameCounts(run, frame), "NEW OBJECT RENDERED WITHOUT WAITING / "+newID)
	return canvas
}

func renderFalseCulled(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "FALSE CULLS / OBJECT ID",
		"LEGACY HISTORY IGNORES POSE AND SCENE REVISION CHANGES")
	falseCull := make(map[string]bool)
	for _, objectID := range frame.NaiveFalseCullIDs {
		falseCull[objectID] = true
	}
	allIDs := make([]string, 0, len(frame.Candidates))
	for _, candidate := range frame.Candidates {
		allIDs = append(allIDs, candidate.ObjectID)
	}
	drawScene(canvas, allIDs, falseCull)
	for _, objectID := range allIDs {
		object, _ := objectByID(objectID)
		if falseCull[objectID] {
			drawEmptyBox(canvas, object, objectID+" WRONG CULL / EMPTY BOX")
			continue
		}
		drawCornerOverlay(canvas, object, objectID+" STALE / PASS", colStale)
	}
	warning := "LEGACY FALSE CULLS: " + fmt.Sprint(run.Report.Summary.NaiveFalseCullCount)
	drawFooter(canvas, frameCounts(run, frame), warning)
	return canvas
}

func renderNaiveEmpty(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "LEGACY RESULT / EMPTY BOX",
		"STALE OCCLUDED RESULT IS TREATED AS CURRENT")
	falseCull := make(map[string]bool)
	for _, objectID := range frame.NaiveFalseCullIDs {
		falseCull[objectID] = true
	}
	allIDs := make([]string, 0, len(frame.Candidates))
	for _, candidate := range frame.Candidates {
		allIDs = append(allIDs, candidate.ObjectID)
	}
	drawScene(canvas, allIDs, falseCull)
	for _, objectID := range allIDs {
		object, _ := objectByID(objectID)
		if falseCull[objectID] {
			drawEmptyBox(canvas, object, objectID+" EMPTY BOX")
		}
	}
	boxID := ""
	if len(frame.NaiveFalseCullIDs) > 0 {
		boxID = frame.NaiveFalseCullIDs[0]
	}
	drawFooter(canvas, frameCounts(run, frame), "LEGACY EMPTY BOX / "+boxID)
	return canvas
}

func renderFinal(run occlusion.Run, frameIndex int) *Canvas {
	canvas, frame := baseFrame(run, frameIndex, "FINAL IMAGE",
		"FRESH QUERY RESULT / NO FALSE CULLS")
	drawScene(canvas, frame.PassedObjectIDs, nil)
	drawFooter(canvas, frameCounts(run, frame), "SAFE FALSE CULLS: 0")
	return canvas
}

func decisionLabel(candidate occlusion.Candidate) (color.RGBA, string) {
	switch candidate.Status {
	case occlusion.StatusPassNewObject:
		return colNew, "NEW / PENDING"
	case occlusion.StatusPassStale:
		return colStale, "STALE / PASS"
	case occlusion.StatusCullFreshHidden:
		return colCull, "CULL"
	case occlusion.StatusPassVisible:
		return colPass, "PASS"
	default:
		return colPending, "PENDING"
	}
}

func firstNewObjectFrame(run occlusion.Run) int {
	for index, frame := range run.Frames {
		if len(frame.NewObjectIDs) > 0 {
			return index
		}
	}
	return 0
}
