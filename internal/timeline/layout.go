package timeline

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type LayoutMode int

const (
	ModeBefore LayoutMode = iota
	ModeAdjusted
	ModeLowDensity
)

func (m LayoutMode) String() string {
	switch m {
	case ModeBefore:
		return "before"
	case ModeAdjusted:
		return "adjusted"
	case ModeLowDensity:
		return "low-density"
	default:
		return "unknown"
	}
}

type LayoutConfig struct {
	Plot               Rect
	LaneYs             []float64
	Legend             Rect
	LabelHeight        float64
	AnchorGap          float64
	FarOffset          float64
	LabelPadding       float64
	CursorHalfWidth    float64
	ForecastHidePx     float64
	ForecastFadePx     float64
	MinAlpha           float64
	LabelMinWidth      float64
	LabelHorizontalPad float64
}

func DefaultLayoutConfig(plot Rect, laneYs []float64, legend Rect) LayoutConfig {
	return LayoutConfig{
		Plot:               plot,
		LaneYs:             append([]float64(nil), laneYs...),
		Legend:             legend,
		LabelHeight:        40,
		AnchorGap:          14,
		FarOffset:          46,
		LabelPadding:       9,
		CursorHalfWidth:    9,
		ForecastHidePx:     64,
		ForecastFadePx:     132,
		MinAlpha:           0.08,
		LabelMinWidth:      150,
		LabelHorizontalPad: 28,
	}
}

func (c LayoutConfig) Validate(scene Scene) error {
	if c.Plot.W <= 0 || c.Plot.H <= 0 {
		return fmt.Errorf("layout plot must have positive size")
	}
	if len(c.LaneYs) != len(scene.Timelines) {
		return fmt.Errorf("got %d lane coordinates for %d timelines", len(c.LaneYs), len(scene.Timelines))
	}
	if c.LabelHeight <= 0 || c.AnchorGap < 0 || c.FarOffset < 0 {
		return fmt.Errorf("label metrics are invalid")
	}
	if c.Legend.W <= 0 || c.Legend.H <= 0 {
		return fmt.Errorf("legend must have a positive reserved box")
	}
	return nil
}

type LabelPlacement struct {
	EventID      string
	TimelineID   string
	Label        string
	WorldTime    float64
	Priority     int
	Focus        bool
	Anchor       Vec2
	Box          Rect
	Alpha        float64
	Visible      bool
	Conflict     bool
	ForecastHide bool
	HiddenReason string
	Candidate    int
}

type Layout struct {
	Mode          LayoutMode
	View          Viewport
	Config        LayoutConfig
	Placements    []LabelPlacement
	VisibleCount  int
	HiddenCount   int
	FadedCount    int
	ConflictCount int
	ForecastHides int
	NoSpaceHides  int
	Cursor        *CursorAnchor
}

func (l Layout) Placement(eventID string) (LabelPlacement, bool) {
	for _, p := range l.Placements {
		if p.EventID == eventID {
			return p, true
		}
	}
	return LabelPlacement{}, false
}

// CursorAnchor is recomputed from the focus event's world time for every
// viewport. It intentionally has no cached X coordinate in the scene.
type CursorAnchor struct {
	EventID   string
	WorldTime float64
	X         float64
	Y         float64
	Rect      Rect
}

type candidate struct {
	box   Rect
	score float64
	index int
}

type forecastItem struct {
	event Event
	alpha float64
}

func BuildLayout(scene Scene, view Viewport, cfg LayoutConfig, mode LayoutMode) (Layout, error) {
	if err := scene.Validate(); err != nil {
		return Layout{}, err
	}
	if err := view.Validate(); err != nil {
		return Layout{}, err
	}
	if err := cfg.Validate(scene); err != nil {
		return Layout{}, err
	}

	out := Layout{Mode: mode, View: view, Config: cfg}
	if focus, ok := scene.FocusEvent(); ok {
		lane := scene.TimelineIndex(focus.TimelineID)
		x := view.Project(focus.WorldTime)
		y := cfg.LaneYs[lane]
		out.Cursor = &CursorAnchor{
			EventID:   focus.ID,
			WorldTime: focus.WorldTime,
			X:         x,
			Y:         y,
			Rect: Rect{
				X: x - cfg.CursorHalfWidth,
				Y: cfg.Plot.Y,
				W: cfg.CursorHalfWidth * 2,
				H: cfg.Plot.H,
			},
		}
	}

	alpha := forecastVisibility(scene, view, cfg, mode)
	ordered := layoutOrder(scene)
	placed := make([]LabelPlacement, 0, len(ordered))
	occupied := make([]Rect, 0, len(ordered))

	for _, ev := range ordered {
		lane := scene.TimelineIndex(ev.TimelineID)
		anchor := Vec2{X: view.Project(ev.WorldTime), Y: cfg.LaneYs[lane]}
		width := LabelWidth(ev, cfg)
		p := LabelPlacement{
			EventID:    ev.ID,
			TimelineID: ev.TimelineID,
			Label:      ev.Label,
			WorldTime:  ev.WorldTime,
			Priority:   ev.Priority,
			Focus:      ev.Focus,
			Anchor:     anchor,
			Alpha:      alpha[ev.ID],
		}
		if ev.WorldTime < view.TimeStart || ev.WorldTime > view.TimeEnd {
			p.Alpha = 0
			p.HiddenReason = "outside"
			placed = append(placed, p)
			continue
		}
		if mode == ModeBefore {
			p.Alpha = 1
		}
		if p.Alpha < cfg.MinAlpha {
			p.Alpha = 0
			p.HiddenReason = "forecast"
			p.ForecastHide = true
			out.ForecastHides++
			placed = append(placed, p)
			continue
		}

		var box Rect
		var ok bool
		if mode == ModeBefore {
			box = Rect{
				X: anchor.X - width/2,
				Y: anchor.Y - cfg.AnchorGap - cfg.LabelHeight,
				W: width,
				H: cfg.LabelHeight,
			}
			box.X = clamp(box.X, cfg.Plot.X+3, cfg.Plot.Right()-width-3)
			box.Y = clamp(box.Y, cfg.Plot.Y+3, cfg.Plot.Bottom()-cfg.LabelHeight-3)
			p.Candidate = 0
			ok = true
		} else {
			box, p.Candidate, ok = chooseCandidate(anchor, width, cfg, occupied, out.Cursor)
		}
		if !ok && mode != ModeBefore {
			p.Alpha = 0
			p.HiddenReason = "no-space"
			out.NoSpaceHides++
			placed = append(placed, p)
			continue
		}

		p.Box = box
		p.Visible = true
		if p.Alpha < 0.999 {
			out.FadedCount++
		}
		out.VisibleCount++
		placed = append(placed, p)
		occupied = append(occupied, box)
	}

	out.ConflictCount = markConflicts(placed, cfg, out.Cursor)
	out.Placements = placed
	out.HiddenCount = len(placed) - out.VisibleCount
	return out, nil
}

func layoutOrder(scene Scene) []Event {
	out := append([]Event(nil), scene.Events...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Focus != out[j].Focus {
			return out[i].Focus
		}
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		if out[i].WorldTime != out[j].WorldTime {
			return out[i].WorldTime < out[j].WorldTime
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func forecastVisibility(scene Scene, view Viewport, cfg LayoutConfig, mode LayoutMode) map[string]float64 {
	alphas := make(map[string]float64, len(scene.Events))
	for _, ev := range scene.Events {
		alphas[ev.ID] = 1
	}
	if mode == ModeBefore {
		return alphas
	}

	hidePx, fadePx := cfg.ForecastHidePx, cfg.ForecastFadePx
	if mode == ModeLowDensity {
		hidePx, fadePx = 220, 280
	}

	kept := make([]forecastItem, 0, len(scene.Events))
	for _, ev := range layoutOrder(scene) {
		evLane := scene.TimelineIndex(ev.TimelineID)
		alpha := 1.0
		for _, other := range kept {
			otherLane := scene.TimelineIndex(other.event.TimelineID)
			if evLane != otherLane {
				continue
			}
			dx := math.Abs(view.Project(ev.WorldTime) - view.Project(other.event.WorldTime))
			if dx >= fadePx {
				continue
			}
			if dx <= hidePx {
				alpha = 0
				break
			}
			t := (dx - hidePx) / (fadePx - hidePx)
			alpha = math.Min(alpha, 0.38+0.62*t)
		}
		if ev.Focus {
			alpha = 1
		}
		alphas[ev.ID] = alpha
		if alpha >= cfg.MinAlpha {
			kept = append(kept, forecastItem{event: ev, alpha: alpha})
		}
	}
	return alphas
}

func chooseCandidate(anchor Vec2, width float64, cfg LayoutConfig, occupied []Rect, cursor *CursorAnchor) (Rect, int, bool) {
	yOffsets := []float64{
		-cfg.AnchorGap - cfg.LabelHeight/2,
		cfg.AnchorGap + cfg.LabelHeight/2,
		-cfg.AnchorGap - cfg.LabelHeight/2 - cfg.FarOffset,
		cfg.AnchorGap + cfg.LabelHeight/2 + cfg.FarOffset,
	}
	xOffsets := []float64{
		0,
		width/2 + 16,
		-width/2 - 16,
		width/2 + 42,
		-width/2 - 42,
	}
	all := make([]candidate, 0, len(yOffsets)*len(xOffsets))
	index := 0
	for yi, yOff := range yOffsets {
		for xi, xOff := range xOffsets {
			score := math.Abs(yOff)*1.7 + math.Abs(xOff)*0.55
			if yi >= 2 {
				score += 34
			}
			if xi >= 3 {
				score += 16
			}
			box := Rect{
				X: anchor.X + xOff - width/2,
				Y: anchor.Y + yOff - cfg.LabelHeight/2,
				W: width,
				H: cfg.LabelHeight,
			}
			all = append(all, candidate{box: box, score: score, index: index})
			index++
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score < all[j].score
		}
		return all[i].index < all[j].index
	})
	for _, c := range all {
		if candidateFits(c.box, cfg, occupied, cursor) {
			return c.box, c.index, true
		}
	}
	return Rect{}, -1, false
}

func candidateFits(box Rect, cfg LayoutConfig, occupied []Rect, cursor *CursorAnchor) bool {
	if !cfg.Plot.ContainsRect(box.Expand(3)) {
		return false
	}
	if box.Expand(cfg.LabelPadding).Intersects(cfg.Legend) {
		return false
	}
	for _, laneY := range cfg.LaneYs {
		laneBand := Rect{X: cfg.Plot.X, Y: laneY - 5, W: cfg.Plot.W, H: 10}
		if box.Expand(3).Intersects(laneBand) {
			return false
		}
	}
	if cursor != nil && box.Expand(2).Intersects(cursor.Rect) {
		return false
	}
	for _, other := range occupied {
		if box.Expand(cfg.LabelPadding / 2).Intersects(other) {
			return false
		}
	}
	return true
}

func markConflicts(placements []LabelPlacement, cfg LayoutConfig, cursor *CursorAnchor) int {
	count := 0
	for i := range placements {
		if !placements[i].Visible {
			continue
		}
		a := placements[i].Box
		if !cfg.Plot.ContainsRect(a) || a.Intersects(cfg.Legend) {
			placements[i].Conflict = true
			count++
		}
		if cursor != nil && a.Intersects(cursor.Rect) {
			placements[i].Conflict = true
			count++
		}
		for j := 0; j < i; j++ {
			if !placements[j].Visible {
				continue
			}
			if a.Expand(2).Intersects(placements[j].Box) {
				placements[i].Conflict = true
				placements[j].Conflict = true
				count++
			}
		}
	}
	return count
}

func LabelWidth(ev Event, cfg LayoutConfig) float64 {
	width := float64(TextWidth(strings.ToUpper(ev.Label), 2)) + cfg.LabelHorizontalPad
	return math.Max(cfg.LabelMinWidth, width)
}
