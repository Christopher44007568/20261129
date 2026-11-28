package demo

import (
	"image/color"

	"timelinecollision/internal/timeline"
)

const (
	CanvasWidth  = 1600
	CanvasHeight = 1000
)

func Scene() timeline.Scene {
	return timeline.Scene{
		Timelines: []timeline.Timeline{
			{ID: "orbital", Name: "ORBITAL", Color: color.RGBA{R: 0x67, G: 0xE8, B: 0xF9, A: 255}},
			{ID: "market", Name: "MARKET", Color: color.RGBA{R: 0xFB, G: 0xBF, B: 0x24, A: 255}},
			{ID: "research", Name: "RESEARCH", Color: color.RGBA{R: 0xC0, G: 0x84, B: 0xFC, A: 255}},
			{ID: "deploy", Name: "DEPLOY", Color: color.RGBA{R: 0x86, G: 0xEF, B: 0xAC, A: 255}},
		},
		Events: []timeline.Event{
			{ID: "o1", TimelineID: "orbital", Label: "UPLINK WINDOW", WorldTime: 10, Priority: 3},
			{ID: "o2", TimelineID: "orbital", Label: "STATION HANDOFF", WorldTime: 34, Priority: 4},
			{ID: "o3", TimelineID: "orbital", Label: "ORBIT BURN", WorldTime: 38, Priority: 6},
			{ID: "o4", TimelineID: "orbital", Label: "TELEMETRY GAP", WorldTime: 52, Priority: 2},
			{ID: "m1", TimelineID: "market", Label: "OPEN AUCTION", WorldTime: 22, Priority: 3},
			{ID: "m2", TimelineID: "market", Label: "VOLATILITY HALT", WorldTime: 45, Priority: 7},
			{ID: "m3", TimelineID: "market", Label: "LIQUIDITY LOCK", WorldTime: 49, Priority: 5},
			{ID: "m4", TimelineID: "market", Label: "CLOSING BELL", WorldTime: 58, Priority: 3},
			{ID: "r1", TimelineID: "research", Label: "MODEL CHECKPOINT", WorldTime: 30, Priority: 4},
			{ID: "r2", TimelineID: "research", Label: "EVAL COMPLETE", WorldTime: 46, Priority: 9, Focus: true},
			{ID: "r3", TimelineID: "research", Label: "BENCHMARK SYNC", WorldTime: 51, Priority: 5},
			{ID: "r4", TimelineID: "research", Label: "PUBLISH REPORT", WorldTime: 66, Priority: 2},
			{ID: "d1", TimelineID: "deploy", Label: "CANARY 25%", WorldTime: 40, Priority: 6},
			{ID: "d2", TimelineID: "deploy", Label: "REGION SHIFT", WorldTime: 44, Priority: 5},
			{ID: "d3", TimelineID: "deploy", Label: "ROLLBACK GATE", WorldTime: 50, Priority: 8},
			{ID: "d4", TimelineID: "deploy", Label: "GLOBAL RELEASE", WorldTime: 62, Priority: 4},
			{ID: "d5", TimelineID: "deploy", Label: "FREEZE WINDOW", WorldTime: 72, Priority: 2},
		},
	}
}

func View() timeline.Viewport {
	return timeline.Viewport{TimeStart: 0, TimeEnd: 80, X0: 232, X1: 1270}
}

func LayoutConfig() timeline.LayoutConfig {
	laneYs := []float64{326, 452, 578, 704}
	plot := timeline.Rect{X: 232, Y: 252, W: 1038, H: 598}
	legend := timeline.Rect{X: 1310, Y: 252, W: 218, H: 598}
	return timeline.DefaultLayoutConfig(plot, laneYs, legend)
}
