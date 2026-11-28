package mapview

import (
	"fmt"
	"math"
	"regexp"
)

var safeViewID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// View describes one viewport. PixelsPerWorldUnit encodes zoom and Center is
// the world-space point at the middle of the viewport.
type View struct {
	ID                    string     `json:"id"`
	Title                 string     `json:"title"`
	Tier                  ViewTier   `json:"tier"`
	Width                 int        `json:"width"`
	Height                int        `json:"height"`
	Center                WorldPoint `json:"center"`
	PixelsPerWorldUnit    float64    `json:"pixelsPerWorldUnit"`
	Background            string     `json:"background,omitempty"`
	LabelCollisionPadding float64    `json:"labelCollisionPadding,omitempty"`
}

// WidthFloat returns the viewport width in float pixels.
func (v View) WidthFloat() float64 { return float64(v.Width) }

// HeightFloat returns the viewport height in float pixels.
func (v View) HeightFloat() float64 { return float64(v.Height) }

// Viewport returns the bounds of the visible pixel rectangle.
func (v View) Viewport() Rect {
	return Rect{X: 0, Y: 0, Width: v.WidthFloat(), Height: v.HeightFloat()}
}

// Project maps a world anchor to a viewport position. This is the only place
// a label's anchor is converted; collision resolution never alters the result.
func (v View) Project(p WorldPoint) ScreenPoint {
	return ScreenPoint{
		X: (p.X-v.Center.X)*v.PixelsPerWorldUnit + v.WidthFloat()/2,
		Y: (v.Center.Y-p.Y)*v.PixelsPerWorldUnit + v.HeightFloat()/2,
	}
}

// ToWorld is the inverse of Project.
func (v View) ToWorld(p ScreenPoint) WorldPoint {
	return WorldPoint{
		X: (p.X-v.WidthFloat()/2)/v.PixelsPerWorldUnit + v.Center.X,
		Y: v.Center.Y - (p.Y-v.HeightFloat()/2)/v.PixelsPerWorldUnit,
	}
}

// ScaleFor returns the world-units-per-pixel ratio implied by the view at a
// given screen zoom. It is useful when building nested label levels.
func ScaleFor(zoom float64) float64 {
	return 1 / math.Pow(2, zoom)
}

// Validate checks the view before layout or rendering.
func (v View) Validate() error {
	if v.ID == "" {
		return fmt.Errorf("view has empty id")
	}
	if !safeViewID.MatchString(v.ID) {
		return fmt.Errorf("view id %q must contain only letters, digits, hyphen, or underscore", v.ID)
	}
	if v.Width <= 0 || v.Height <= 0 {
		return fmt.Errorf("view %q has invalid dimensions %dx%d", v.ID, v.Width, v.Height)
	}
	if !isFinite(v.PixelsPerWorldUnit) || v.PixelsPerWorldUnit <= 0 {
		return fmt.Errorf("view %q has invalid scale", v.ID)
	}
	if !isFinite(v.Center.X) || !isFinite(v.Center.Y) {
		return fmt.Errorf("view %q has non-finite center", v.ID)
	}
	switch v.Tier {
	case ViewLarge, ViewMedium, ViewSmall:
	default:
		return fmt.Errorf("view %q has unknown tier %q", v.ID, v.Tier)
	}
	return nil
}

// TextMetrics is the deterministic result of measuring one label.
type TextMetrics struct {
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	Baseline float64 `json:"baseline"`
}

// Measurer provides glyph-independent text bounds. The default implementation
// uses conservative CJK/Latin estimates, so no graphics SDK or font database
// is required.
type Measurer interface {
	Measure(text string, style TextStyle) TextMetrics
}

// HeuristicMeasurer estimates text size from Unicode width classes. The
// estimates are intentionally conservative: over-reserving space prevents
// overlapping labels, while the SVG renderer still draws text normally.
type HeuristicMeasurer struct {
	LineHeight float64
}

// Measure implements Measurer.
func (m HeuristicMeasurer) Measure(text string, style TextStyle) TextMetrics {
	lineHeight := m.LineHeight
	if lineHeight <= 0 {
		lineHeight = 1.2
	}
	fontSize := style.FontSize
	if fontSize <= 0 {
		fontSize = DefaultTextStyle(TierPrimary).FontSize
	}
	lines := 1
	width := 0.0
	current := 0.0
	for _, r := range text {
		if r == '\n' {
			if current > width {
				width = current
			}
			current = 0
			lines++
			continue
		}
		current += fontSize*runeWidthEm(r) + style.LetterSpacing
	}
	if current > width {
		width = current
	}
	return TextMetrics{
		Width:    width,
		Height:   float64(lines) * fontSize * lineHeight,
		Baseline: fontSize * 0.8,
	}
}

func runeWidthEm(r rune) float64 {
	switch {
	case r == ' ' || r == '\t':
		return 0.35
	case r >= 0x2E80 && r <= 0x9FFF: // CJK, kana, hangul compatibility
		return 1.0
	case r >= 0xAC00 && r <= 0xD7AF: // Hangul syllables
		return 1.0
	case r >= 0xF900 && r <= 0xFAFF: // CJK compatibility ideographs
		return 1.0
	case r >= 0xFF00 && r <= 0xFFEF: // Full-width forms
		return 1.0
	case r >= 0x1F000: // Emoji and pictographs
		return 1.0
	case r == 'i' || r == 'l' || r == 'I' || r == '.' || r == ',':
		return 0.32
	default:
		return 0.62
	}
}
