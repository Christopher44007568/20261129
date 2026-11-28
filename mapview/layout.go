package mapview

import (
	"fmt"
	"sort"
)

// HideReason explains why a label is absent from the painted label layer.
type HideReason string

const (
	HiddenByTier      HideReason = "tier"
	HiddenByCollision HideReason = "collision"
	HiddenOutsideView HideReason = "outside-view"
)

// LabelPlacement is a label that survived both the hierarchy cut and
// collision avoidance. Anchor is exactly View.Project(WorldAnchor); Box is
// only Anchor plus the label's fixed OffsetPixels and text bounds.
type LabelPlacement struct {
	FeatureID    string      `json:"featureId"`
	Layer        LayerID     `json:"layer"`
	Text         string      `json:"text"`
	Tier         LabelTier   `json:"tier"`
	Priority     int         `json:"priority"`
	WorldAnchor  WorldPoint  `json:"worldAnchor"`
	OffsetPixels ScreenPoint `json:"offsetPixels"`
	Anchor       ScreenPoint `json:"anchor"`
	Box          Rect        `json:"box"`
	Metrics      TextMetrics `json:"metrics"`
	Style        TextStyle   `json:"style"`
}

// HiddenLabel records suppressed labels for diagnostics and legend counts.
type HiddenLabel struct {
	FeatureID   string     `json:"featureId"`
	Layer       LayerID    `json:"layer"`
	Text        string     `json:"text"`
	Tier        LabelTier  `json:"tier"`
	Priority    int        `json:"priority"`
	WorldAnchor WorldPoint `json:"worldAnchor"`
	Reason      HideReason `json:"reason"`
}

// LegendEntry is derived from the layer list, never from placed labels. A
// layer whose labels were all filtered out still appears in the legend.
type LegendEntry struct {
	Layer         LayerID      `json:"layer"`
	Name          string       `json:"name"`
	Color         string       `json:"color"`
	Kind          GeometryKind `json:"kind"`
	TotalLabels   int          `json:"totalLabels"`
	VisibleLabels int          `json:"visibleLabels"`
	HiddenLabels  int          `json:"hiddenLabels"`
}

// Layout is the complete deterministic result for one view.
type Layout struct {
	View   View             `json:"view"`
	Labels []LabelPlacement `json:"labels"`
	Hidden []HiddenLabel    `json:"hiddenLabels"`
	Legend []LegendEntry    `json:"legend"`
}

// VisibleLabels returns labels painted for the requested layer.
func (l Layout) VisibleLabels(layer LayerID) []LabelPlacement {
	var visible []LabelPlacement
	for _, placement := range l.Labels {
		if placement.Layer == layer {
			visible = append(visible, placement)
		}
	}
	return visible
}

// LayoutMap lays out labels using the dependency-free heuristic measurer.
func LayoutMap(m Map, view View) (Layout, error) {
	return LayoutMapWithMeasurer(m, view, HeuristicMeasurer{})
}

// LayoutMapWithMeasurer allows callers to inject deterministic text metrics.
func LayoutMapWithMeasurer(m Map, view View, measurer Measurer) (Layout, error) {
	if err := m.Validate(); err != nil {
		return Layout{}, fmt.Errorf("validate map: %w", err)
	}
	if err := view.Validate(); err != nil {
		return Layout{}, err
	}
	if measurer == nil {
		return Layout{}, fmt.Errorf("measurer is nil")
	}

	legend := buildLegend(m)
	legendIndex := make(map[LayerID]int, len(legend))
	for i, entry := range legend {
		legendIndex[entry.Layer] = i
	}

	type candidate struct {
		feature Feature
		label   Label
		style   TextStyle
		anchor  ScreenPoint
		box     Rect
		metrics TextMetrics
	}

	candidates := make([]candidate, 0, len(m.Features))
	hidden := make([]HiddenLabel, 0)
	for _, feature := range m.Features {
		if feature.Label == nil {
			continue
		}
		label := *feature.Label
		entry := legendIndex[feature.Layer]
		legend[entry].TotalLabels++
		if !view.Tier.Allows(label.Tier) {
			hidden = append(hidden, HiddenLabel{
				FeatureID:   feature.ID,
				Layer:       feature.Layer,
				Text:        label.Text,
				Tier:        label.Tier,
				Priority:    label.Priority,
				WorldAnchor: label.WorldAnchor,
				Reason:      HiddenByTier,
			})
			continue
		}
		style := label.EffectiveStyle()
		metrics := measurer.Measure(label.Text, style)
		anchor := view.Project(label.WorldAnchor)
		center := ScreenPoint{
			X: anchor.X + label.OffsetPixels.X,
			Y: anchor.Y + label.OffsetPixels.Y,
		}
		box := Rect{
			X:      center.X - metrics.Width/2,
			Y:      center.Y - metrics.Height/2,
			Width:  metrics.Width,
			Height: metrics.Height,
		}
		candidates = append(candidates, candidate{
			feature: feature,
			label:   label,
			style:   style,
			anchor:  anchor,
			box:     box,
			metrics: metrics,
		})
	}

	// Priority is evaluated before tier so a caller can explicitly promote a
	// secondary landmark. The final ID tie-break keeps output reproducible.
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.label.Priority != b.label.Priority {
			return a.label.Priority > b.label.Priority
		}
		if a.label.Tier != b.label.Tier {
			return a.label.Tier < b.label.Tier
		}
		return a.feature.ID < b.feature.ID
	})

	padding := view.LabelCollisionPadding
	if padding < 0 {
		padding = 0
	}
	placedBoxes := make([]Rect, 0, len(candidates))
	placements := make([]LabelPlacement, 0, len(candidates))
	viewport := view.Viewport()
	for _, item := range candidates {
		reason := HideReason("")
		if !item.box.Intersects(viewport, 0) {
			reason = HiddenOutsideView
		}
		if reason == "" {
			for _, occupied := range placedBoxes {
				if item.box.Intersects(occupied, padding) {
					reason = HiddenByCollision
					break
				}
			}
		}
		if reason != "" {
			hidden = append(hidden, HiddenLabel{
				FeatureID:   item.feature.ID,
				Layer:       item.feature.Layer,
				Text:        item.label.Text,
				Tier:        item.label.Tier,
				Priority:    item.label.Priority,
				WorldAnchor: item.label.WorldAnchor,
				Reason:      reason,
			})
			continue
		}
		placedBoxes = append(placedBoxes, item.box)
		placements = append(placements, LabelPlacement{
			FeatureID:    item.feature.ID,
			Layer:        item.feature.Layer,
			Text:         item.label.Text,
			Tier:         item.label.Tier,
			Priority:     item.label.Priority,
			WorldAnchor:  item.label.WorldAnchor,
			OffsetPixels: item.label.OffsetPixels,
			Anchor:       item.anchor,
			Box:          item.box,
			Metrics:      item.metrics,
			Style:        item.style,
		})
		legend[entryFor(legend, item.feature.Layer)].VisibleLabels++
	}

	for i := range legend {
		legend[i].HiddenLabels = legend[i].TotalLabels - legend[i].VisibleLabels
	}
	sort.SliceStable(hidden, func(i, j int) bool {
		if hidden[i].Priority != hidden[j].Priority {
			return hidden[i].Priority > hidden[j].Priority
		}
		return hidden[i].FeatureID < hidden[j].FeatureID
	})

	return Layout{
		View:   view,
		Labels: placements,
		Hidden: hidden,
		Legend: legend,
	}, nil
}

func buildLegend(m Map) []LegendEntry {
	layers := m.SortedLayers()
	legend := make([]LegendEntry, 0, len(layers))
	for _, layer := range layers {
		legend = append(legend, LegendEntry{
			Layer: layer.ID,
			Name:  layer.Name,
			Color: layer.Color,
			Kind:  layer.Kind,
		})
	}
	return legend
}

func entryFor(legend []LegendEntry, layer LayerID) int {
	for i := range legend {
		if legend[i].Layer == layer {
			return i
		}
	}
	return 0
}
