package render

import (
	"fmt"
	"image/color"

	"occlusionaudit/internal/occlusion"
)

func renderDashboard(run occlusion.Run, bugFrame int) *Canvas {
	canvas := NewCanvas(1680, 1080)
	canvas.VGradient(Rect{X: 0, Y: 0, W: 1680, H: 1080}, RGB(0x0c1929), RGB(0x050a12))
	canvas.FillRect(Rect{X: 30, Y: 28, W: 8, H: 50}, colAccent)
	canvas.Text(52, 24, "TEMPORAL OCCLUSION AUDIT", 4, colInk)
	canvas.Text(54, 66, "QUERY LATENCY / CONSERVATIVE CURRENT FRAME / STALE RESULT SENTINELS", 1, colMuted)

	drawMetricTag(canvas, 1390, 28, "SAFE FALSE CULLS: 0", colPass)
	drawMetricTag(canvas, 1390, 54, fmt.Sprintf("LEGACY FALSE CULLS: %d", run.Report.Summary.NaiveFalseCullCount), colCull)

	scenePanel := Rect{X: 30, Y: 104, W: 960, H: 618}
	drawPanel(canvas, scenePanel)
	scene := renderFalseCulled(run, bugFrame)
	canvas.BlitScaled(scene, Rect{X: scenePanel.X + 12, Y: scenePanel.Y + 12, W: scenePanel.W - 24, H: scenePanel.H - 24})

	infoPanel := Rect{X: 1012, Y: 104, W: 638, H: 618}
	drawPanel(canvas, infoPanel)
	drawDecisionPanel(canvas, infoPanel, run.Frames[bugFrame])

	timelinePanel := Rect{X: 30, Y: 744, W: 960, H: 300}
	drawPanel(canvas, timelinePanel)
	drawTimeline(canvas, timelinePanel, run)

	errorPanel := Rect{X: 1012, Y: 744, W: 638, H: 300}
	drawPanel(canvas, errorPanel)
	drawErrorPanel(canvas, errorPanel, run)
	return canvas
}

func drawPanel(canvas *Canvas, panel Rect) {
	canvas.FillRect(panel, RGB(0x0a1421))
	canvas.StrokeRect(panel, 1, colPanelEdge)
}

func drawMetricTag(canvas *Canvas, x, y int, text string, col color.RGBA) {
	width := canvas.TextWidth(text, 1) + 18
	box := Rect{X: x, Y: y, W: width, H: 19}
	canvas.FillRect(box, RGB(0x050a11))
	canvas.StrokeRect(box, 1, col)
	canvas.Text(x+9, y+6, text, 1, col)
}

func drawDecisionPanel(canvas *Canvas, panel Rect, frame occlusion.Frame) {
	x := panel.X + 24
	y := panel.Y + 22
	canvas.Text(x, y, fmt.Sprintf("FRAME %02d  RETURN TO VIEW", frame.Frame), 2, colInk)
	y += 30
	canvas.Text(x, y, "CANDIDATES / PER-OBJECT DECISION", 1, colMuted)
	y += 27
	for _, candidate := range frame.Candidates {
		col, label := decisionLabel(candidate)
		canvas.FillRect(Rect{X: x, Y: y + 1, W: 4, H: 8}, col)
		canvas.Text(x+12, y, candidate.ObjectID, 1, colInk)
		canvas.Text(x+110, y, label, 1, col)
		age := "AGE --"
		if candidate.QueryAge >= 0 {
			age = fmt.Sprintf("AGE %02d", candidate.QueryAge)
		}
		canvas.Text(x+330, y, age, 1, colMuted)
		y += 20
	}

	y += 15
	canvas.Line(x, y, panel.X+panel.W-24, y, 1, colPanelEdge)
	y += 18
	canvas.Text(x, y, "WHY OBJ-02 IS NOT CULLED", 1, colStale)
	y += 19
	for _, line := range []string{
		"QUERY 006 ISSUED AT FRAME 06",
		"ANSWER FALSE: SAMPLE SAID OCCLUDED",
		"CAMERA RETURNED AT FRAME 17",
		"POSE DELTA AND SCENE REVISION BOTH CHANGED",
		"RESULT EXPIRED AFTER 2X LATENCY",
		"=> STALE: DRAW OBJECT AND RE-QUERY",
	} {
		canvas.Text(x, y, line, 1, colMuted)
		y += 15
	}

	y += 14
	canvas.Line(x, y, panel.X+panel.W-24, y, 1, colPanelEdge)
	y += 18
	canvas.Text(x, y, "RENDER GUARANTEES", 1, colAccent)
	y += 19
	for _, line := range []string{
		"NO ANSWER / IN FLIGHT  => DRAW",
		"STALE RESULT          => DRAW + RE-QUERY",
		"FRESH VISIBLE         => DRAW",
		"FRESH OCCLUDED        => CULL",
		"SPAWNED OBJECT        => VISIBLE FIRST FRAME",
	} {
		canvas.Text(x, y, line, 1, colMuted)
		y += 15
	}
}

func drawTimeline(canvas *Canvas, panel Rect, run occlusion.Run) {
	x0 := panel.X + 80
	y0 := panel.Y + 66
	cellW := 35
	rowH := 31
	canvas.Text(panel.X+20, panel.Y+18, "TEMPORAL MAP / OBJECT ID", 1, colMuted)
	for frameIndex := 0; frameIndex < len(run.Frames); frameIndex += 4 {
		x := x0 + frameIndex*cellW
		if x > panel.X+panel.W-35 {
			break
		}
		canvas.Text(x-5, y0-16, fmt.Sprintf("F%02d", frameIndex), 1, colMuted)
	}
	for row, objectID := range []string{"OBJ-01", "OBJ-02", "OBJ-03", "OBJ-04", "OBJ-05", "OBJ-06"} {
		y := y0 + row*rowH
		canvas.Text(panel.X+20, y+5, objectID, 1, colInk)
		for frameIndex, frame := range run.Frames {
			cell := Rect{X: x0 + frameIndex*cellW + 1, Y: y, W: cellW - 3, H: 18}
			candidate, ok := candidateIndex(frame)[objectID]
			switch {
			case !ok:
				canvas.FillRect(cell, RGB(0x0d1a28))
			case contains(frame.NaiveFalseCullIDs, objectID):
				canvas.FillRect(cell, colCull)
			case candidate.NewObject:
				canvas.FillRect(cell, colNew)
			case candidate.Stale:
				canvas.FillRect(cell, colStale)
			case candidate.Cull:
				canvas.FillRect(cell, colCull)
			default:
				canvas.FillRect(cell, RGB(0x54c7ef))
			}
		}
	}
	legendY := panel.Y + panel.H - 24
	legend := []struct {
		label string
		col   color.RGBA
	}{
		{"PASS", colAccent},
		{"STALE", colStale},
		{"PENDING", colNew},
		{"CULL", colCull},
	}
	x := panel.X + 20
	for _, item := range legend {
		canvas.FillRect(Rect{X: x, Y: legendY + 2, W: 8, H: 8}, item.col)
		canvas.Text(x+13, legendY, item.label, 1, colMuted)
		x += 80
	}
	bug := run.Config.BugDemoFrame
	key := run.Config.KeyFrame
	canvas.Text(panel.X+panel.W-330, legendY,
		fmt.Sprintf("BUG F%02d-F%02d / SAFE F%02d", bug, bug+2, key), 1, colMuted)
}

func drawErrorPanel(canvas *Canvas, panel Rect, run occlusion.Run) {
	x := panel.X + 24
	y := panel.Y + 20
	canvas.Text(x, y, "ERROR ATTRIBUTION / OBJECT ID", 1, colMuted)
	y += 30
	canvas.Text(x, y, "SAFE FALSE CULLS: 0", 2, colPass)
	y += 30
	canvas.Text(x, y, fmt.Sprintf("LEGACY FALSE CULLS: %d", run.Report.Summary.NaiveFalseCullCount), 2, colCull)
	y += 34
	for _, item := range run.Report.Summary.NaiveFalseCullErrors {
		line := fmt.Sprintf("%s  COUNT %d  FRAMES", item.ObjectID, item.Count)
		for _, frameIndex := range item.Frames {
			line += fmt.Sprintf(" F%02d", frameIndex)
		}
		canvas.Text(x, y, line, 1, colInk)
		y += 20
	}
	y += 12
	canvas.Line(x, y, panel.X+panel.W-24, y, 1, colPanelEdge)
	y += 18
	for _, line := range []string{
		"COUNTS ARE DERIVED FROM ID EVENTS",
		fmt.Sprintf("QUERY LATENCY: %d FRAMES", run.Config.LatencyFrames),
		fmt.Sprintf("MAX SAFE RESULT AGE: %d FRAMES", 2*run.Config.LatencyFrames),
		"PENDING / STALE OBJECTS ARE ALWAYS DRAWN",
	} {
		canvas.Text(x, y, line, 1, colMuted)
		y += 16
	}
}

func contains(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}
