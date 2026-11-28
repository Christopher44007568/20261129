// Package mapview provides deterministic, dependency-free map label layout
// and SVG rendering.
package mapview

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// WorldPoint is a position in map space. It is independent of the viewport,
// so it remains the stable source of truth for every label anchor.
type WorldPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ScreenPoint is a position in viewport pixels.
type ScreenPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Bounds describes a world-space rectangle.
type Bounds struct {
	MinX float64 `json:"minX"`
	MinY float64 `json:"minY"`
	MaxX float64 `json:"maxX"`
	MaxY float64 `json:"maxY"`
}

// Rect is a viewport-space rectangle. X and Y identify its top-left corner.
type Rect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Right returns the right edge of the rectangle.
func (r Rect) Right() float64 { return r.X + r.Width }

// Bottom returns the bottom edge of the rectangle.
func (r Rect) Bottom() float64 { return r.Y + r.Height }

// Intersects reports whether two rectangles overlap after expanding both by
// padding.
func (r Rect) Intersects(other Rect, padding float64) bool {
	return r.X-padding < other.Right() &&
		r.Right()+padding > other.X &&
		r.Y-padding < other.Bottom() &&
		r.Bottom()+padding > other.Y
}

// LayerID identifies a map layer. The legend is built from layers, not from
// the labels that happen to survive collision resolution.
type LayerID string

// GeometryKind controls how a layer's features are painted.
type GeometryKind string

const (
	GeometryPoint    GeometryKind = "point"
	GeometryPolyline GeometryKind = "polyline"
	GeometryPolygon  GeometryKind = "polygon"
)

// Layer describes a stable map layer and its visual identity.
type Layer struct {
	ID      LayerID      `json:"id"`
	Name    string       `json:"name"`
	Color   string       `json:"color"`
	Kind    GeometryKind `json:"kind"`
	Order   int          `json:"order"`
	Width   float64      `json:"width,omitempty"`
	Opacity float64      `json:"opacity,omitempty"`
}

// LabelTier is a semantic label level, not a font-size multiplier. At smaller
// map views, whole tiers are removed while the surviving tiers keep readable
// typography.
type LabelTier int

const (
	TierPrimary   LabelTier = iota // city, major waterway, primary arterial
	TierSecondary                  // district, transport hub, secondary arterial
	TierTertiary                   // neighborhood, local street, POI
)

// String returns a stable machine-readable tier name.
func (t LabelTier) String() string {
	switch t {
	case TierPrimary:
		return "primary"
	case TierSecondary:
		return "secondary"
	case TierTertiary:
		return "tertiary"
	default:
		return fmt.Sprintf("tier-%d", int(t))
	}
}

// MarshalJSON emits the human-readable tier name instead of an ordinal.
func (t LabelTier) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

// UnmarshalJSON accepts both names and numeric ordinals.
func (t *LabelTier) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		switch name {
		case "primary":
			*t = TierPrimary
		case "secondary":
			*t = TierSecondary
		case "tertiary":
			*t = TierTertiary
		default:
			return fmt.Errorf("unknown label tier %q", name)
		}
		return nil
	}
	var ordinal int
	if err := json.Unmarshal(data, &ordinal); err != nil {
		return fmt.Errorf("label tier must be a name or ordinal: %w", err)
	}
	if ordinal < int(TierPrimary) || ordinal > int(TierTertiary) {
		return fmt.Errorf("label tier ordinal %d out of range", ordinal)
	}
	*t = LabelTier(ordinal)
	return nil
}

// ViewTier is one of the three requested map views.
type ViewTier string

const (
	ViewLarge  ViewTier = "large"
	ViewMedium ViewTier = "medium"
	ViewSmall  ViewTier = "small"
)

// LabelTierLimit returns the lowest-priority tier retained by the view.
// Large retains every tier; medium drops POIs and local streets; small keeps
// only primary labels.
func (v ViewTier) LabelTierLimit() LabelTier {
	switch v {
	case ViewLarge:
		return TierTertiary
	case ViewMedium:
		return TierSecondary
	default:
		return TierPrimary
	}
}

// Allows reports whether a label tier survives this view's hierarchy cut.
func (v ViewTier) Allows(tier LabelTier) bool {
	return tier >= TierPrimary && tier <= v.LabelTierLimit()
}

// LabelText returns the human-readable hierarchy cut used in the legend.
func (v ViewTier) LabelText() string {
	switch v {
	case ViewLarge:
		return "全部层级"
	case ViewMedium:
		return "主 / 次层级"
	case ViewSmall:
		return "仅主层级"
	default:
		return ""
	}
}

// TextStyle contains SVG-independent typography. FontSize is in pixels and
// does not change with zoom.
type TextStyle struct {
	FontSize      float64 `json:"fontSize"`
	Weight        int     `json:"weight,omitempty"`
	LetterSpacing float64 `json:"letterSpacing,omitempty"`
}

// DefaultTextStyle supplies a readable, fixed size for each semantic tier.
func DefaultTextStyle(tier LabelTier) TextStyle {
	switch tier {
	case TierPrimary:
		return TextStyle{FontSize: 26, Weight: 700}
	case TierSecondary:
		return TextStyle{FontSize: 18, Weight: 600}
	default:
		return TextStyle{FontSize: 13, Weight: 500}
	}
}

// Label is attached to a world-space anchor. OffsetPixels is a deliberately
// fixed offset from that anchor, not a collision-avoidance displacement.
type Label struct {
	Text         string      `json:"text"`
	Tier         LabelTier   `json:"tier"`
	Priority     int         `json:"priority"`
	WorldAnchor  WorldPoint  `json:"worldAnchor"`
	OffsetPixels ScreenPoint `json:"offsetPixels,omitempty"`
	Style        TextStyle   `json:"style,omitempty"`
}

// EffectiveStyle fills zero values with the tier defaults.
func (l Label) EffectiveStyle() TextStyle {
	style := l.Style
	if style.FontSize <= 0 {
		style.FontSize = DefaultTextStyle(l.Tier).FontSize
	}
	if style.Weight <= 0 {
		style.Weight = DefaultTextStyle(l.Tier).Weight
	}
	return style
}

// Feature is a drawable map object. Geometry is always stored in world space.
type Feature struct {
	ID       string       `json:"id"`
	Layer    LayerID      `json:"layer"`
	Kind     GeometryKind `json:"kind"`
	Geometry []WorldPoint `json:"geometry"`
	Label    *Label       `json:"label,omitempty"`
}

// Layer returns the layer declaration for id.
func (m Map) Layer(id LayerID) (Layer, bool) {
	for _, layer := range m.Layers {
		if layer.ID == id {
			return layer, true
		}
	}
	return Layer{}, false
}

// Map is the immutable-ish scene description consumed by layout and render.
type Map struct {
	Name     string    `json:"name"`
	Bounds   Bounds    `json:"bounds"`
	Layers   []Layer   `json:"layers"`
	Features []Feature `json:"features"`
}

// SortedLayers returns layers in paint order, with order and ID tie-breaks.
func (m Map) SortedLayers() []Layer {
	layers := append([]Layer(nil), m.Layers...)
	sort.SliceStable(layers, func(i, j int) bool {
		if layers[i].Order != layers[j].Order {
			return layers[i].Order < layers[j].Order
		}
		return layers[i].ID < layers[j].ID
	})
	return layers
}

// Validate checks the invariants needed by layout and rendering.
func (m Map) Validate() error {
	if len(m.Layers) == 0 {
		return fmt.Errorf("map has no layers")
	}
	layerIDs := make(map[LayerID]struct{}, len(m.Layers))
	for _, layer := range m.Layers {
		if layer.ID == "" {
			return fmt.Errorf("layer has empty id")
		}
		if _, exists := layerIDs[layer.ID]; exists {
			return fmt.Errorf("duplicate layer %q", layer.ID)
		}
		switch layer.Kind {
		case GeometryPoint, GeometryPolyline, GeometryPolygon:
		default:
			return fmt.Errorf("layer %q has unknown geometry kind %q", layer.ID, layer.Kind)
		}
		if layer.Width < 0 {
			return fmt.Errorf("layer %q has negative width", layer.ID)
		}
		if layer.Opacity < 0 || layer.Opacity > 1 {
			return fmt.Errorf("layer %q opacity must be between 0 and 1", layer.ID)
		}
		layerIDs[layer.ID] = struct{}{}
	}
	featureIDs := make(map[string]struct{}, len(m.Features))
	for _, feature := range m.Features {
		if feature.ID == "" {
			return fmt.Errorf("feature has empty id")
		}
		if _, exists := featureIDs[feature.ID]; exists {
			return fmt.Errorf("duplicate feature %q", feature.ID)
		}
		featureIDs[feature.ID] = struct{}{}
		if _, ok := layerIDs[feature.Layer]; !ok {
			return fmt.Errorf("feature %q references unknown layer %q", feature.ID, feature.Layer)
		}
		if len(feature.Geometry) == 0 {
			return fmt.Errorf("feature %q has no geometry", feature.ID)
		}
		if feature.Kind == GeometryPoint && len(feature.Geometry) != 1 {
			return fmt.Errorf("point feature %q must have exactly one point", feature.ID)
		}
		if feature.Kind == GeometryPolyline && len(feature.Geometry) < 2 {
			return fmt.Errorf("polyline feature %q needs at least two points", feature.ID)
		}
		if feature.Kind == GeometryPolygon && len(feature.Geometry) < 3 {
			return fmt.Errorf("polygon feature %q needs at least three points", feature.ID)
		}
		for _, point := range feature.Geometry {
			if !isFinite(point.X) || !isFinite(point.Y) {
				return fmt.Errorf("feature %q has a non-finite geometry point", feature.ID)
			}
		}
		if feature.Label != nil {
			if feature.Label.Text == "" {
				return fmt.Errorf("feature %q has an empty label", feature.ID)
			}
			if feature.Label.Tier < TierPrimary || feature.Label.Tier > TierTertiary {
				return fmt.Errorf("feature %q has invalid label tier %d", feature.ID, feature.Label.Tier)
			}
			if !isFinite(feature.Label.WorldAnchor.X) || !isFinite(feature.Label.WorldAnchor.Y) {
				return fmt.Errorf("feature %q label anchor is not finite", feature.ID)
			}
			if !isFinite(feature.Label.OffsetPixels.X) || !isFinite(feature.Label.OffsetPixels.Y) {
				return fmt.Errorf("feature %q label offset is not finite", feature.ID)
			}
			if feature.Label.Style.FontSize < 0 || feature.Label.Style.LetterSpacing < 0 {
				return fmt.Errorf("feature %q has invalid label typography", feature.ID)
			}
		}
	}
	return nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
