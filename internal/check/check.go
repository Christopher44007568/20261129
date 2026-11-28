// Package check implements vertex-color validation: channel range,
// alpha validity and color-space declaration checks, plus a strictly
// targeted correction pass.
package check

import (
	"math"

	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
)

// Kind is a bitmask of anomaly categories attached to one vertex.
type Kind uint8

const (
	// Range flags R/G/B channels that are non-finite or outside [0,1].
	Range Kind = 1 << iota
	// Alpha flags non-finite or out-of-range transparency values.
	Alpha
	// ColorSpace flags vertices whose declaration is missing/unknown
	// or contradicts the externally expected encoding.
	ColorSpace
)

// String renders the category set used in reports.
func (k Kind) String() string {
	var names []string
	if k&Range != 0 {
		names = append(names, "range")
	}
	if k&Alpha != 0 {
		names = append(names, "alpha")
	}
	if k&ColorSpace != 0 {
		names = append(names, "colorspace")
	}
	if len(names) == 0 {
		return "ok"
	}
	out := names[0]
	for _, n := range names[1:] {
		out += "+" + n
	}
	return out
}

// ChannelFix records one channel's raw and corrected values.
type ChannelFix struct {
	Raw    float64
	Fixed  float64
	Reason string
}

// Issue describes every anomaly found on a single vertex.
type Issue struct {
	Vertex int
	Kinds  Kind
	RGB    [3]ChannelFix
	Alpha  ChannelFix
	// BlendedNRGBA is the final composited display color for
	// transparent vertices (corrected color over the neutral
	// checkerboard mean), 8-bit sRGB values.
	BlendedNRGBA [4]uint8
}

// Report is the full analysis result.
type Report struct {
	MeshName           string
	Declared           colorspace.Space
	DeclaredToken      string
	Assumed            colorspace.Space
	Expected           colorspace.Space
	DeclarationMissing bool
	Mislabeled         bool
	TotalVertices      int
	IssueVertices      int
	Counts             map[Kind]int
	Issues             []Issue
	// Transparent holds the final blended display color of every
	// vertex whose corrected alpha is below 1, including healthy
	// transparent vertices that carry no other anomaly.
	Transparent []Issue

	corrected []mesh.Vertex
	flags     []Kind
}

// IsTarget reports whether the vertex needs any correction.
func (r *Report) IsTarget(vertex int) bool {
	return vertex >= 0 && vertex < len(r.flags) && r.flags[vertex] != 0
}

// CorrectedVertex returns the sanitized vertex color. Non-target
// vertices return byte-identical channel values to the input.
func (r *Report) CorrectedVertex(vertex int) mesh.Vertex {
	return r.corrected[vertex]
}

// Analyze runs all three checks. expect is colorspace.Unknown unless the
// caller has external ground truth; when set, a declaration mismatch is
// reported as a mislabel and expect becomes the assumed encoding.
func Analyze(m *mesh.Mesh, expect colorspace.Space) *Report {
	r := &Report{
		MeshName:      m.Name,
		Declared:      m.ColorSpace,
		DeclaredToken: m.Declared,
		Expected:      expect,
		TotalVertices: len(m.Vertices),
		Counts:        map[Kind]int{},
		corrected:     make([]mesh.Vertex, len(m.Vertices)),
		flags:         make([]Kind, len(m.Vertices)),
	}

	r.analyzeDeclaration(m, expect)

	for i, v := range m.Vertices {
		fixed := v
		var issue Issue
		issue.Vertex = i

		raw := [3]float64{v.R, v.G, v.B}
		for c := 0; c < 3; c++ {
			f, reason, changed := sanitizeColor(raw[c])
			issue.RGB[c] = ChannelFix{Raw: raw[c], Fixed: f, Reason: reason}
			if changed {
				issue.Kinds |= Range
			}
		}
		fixed.R, fixed.G, fixed.B = issue.RGB[0].Fixed, issue.RGB[1].Fixed, issue.RGB[2].Fixed

		af, reason, changed := sanitizeAlpha(v.A, m.HasAlpha)
		issue.Alpha = ChannelFix{Raw: v.A, Fixed: af, Reason: reason}
		if changed {
			issue.Kinds |= Alpha
		}
		fixed.A = af

		if r.DeclarationMissing || r.Mislabeled {
			issue.Kinds |= ColorSpace
		}

		r.flags[i] = issue.Kinds
		r.corrected[i] = fixed
		if fixed.A < 1 {
			issue.BlendedNRGBA = blendVertex(fixed, r.Assumed)
			r.Transparent = append(r.Transparent, issue)
		}
		if issue.Kinds != 0 {
			r.IssueVertices++
			for _, k := range []Kind{Range, Alpha, ColorSpace} {
				if issue.Kinds&k != 0 {
					r.Counts[k]++
				}
			}
			r.Issues = append(r.Issues, issue)
		}
	}
	return r
}

// TransparentVertices returns every vertex whose corrected alpha is
// below 1 together with its final composited display color, including
// vertices whose only anomaly is an invalid alpha value.
func (r *Report) TransparentVertices() []Issue {
	return r.Transparent
}

func (r *Report) analyzeDeclaration(m *mesh.Mesh, expect colorspace.Space) {
	if m.ColorSpace == colorspace.Unknown {
		r.DeclarationMissing = true
		// DCC tools default to sRGB; assume sRGB and flag every vertex.
		r.Assumed = colorspace.SRGB
		return
	}
	if expect != colorspace.Unknown && expect != m.ColorSpace {
		r.Mislabeled = true
		r.Assumed = expect
		return
	}
	r.Assumed = m.ColorSpace
}

// sanitizeColor clamps a color channel into [0,1], mapping non-finite
// values deterministically. The returned bool reports a real change.
func sanitizeColor(v float64) (float64, string, bool) {
	switch {
	case math.IsNaN(v):
		return 0, "NaN replaced with 0", true
	case math.IsInf(v, 1):
		return 1, "+Inf clamped to 1", true
	case math.IsInf(v, -1):
		return 0, "-Inf clamped to 0", true
	case v < 0:
		return 0, "negative value clamped to 0", true
	case v > 1:
		return 1, "value above 1 clamped to 1", true
	default:
		return v, "", false
	}
}

// sanitizeAlpha validates transparency. NaN means "no usable alpha" and
// resolves to opaque 1.0, matching the glTF/COLLADA fallback convention.
func sanitizeAlpha(v float64, hasAlpha bool) (float64, string, bool) {
	if !hasAlpha {
		// Implicit alpha never counts as an anomaly.
		return 1, "", false
	}
	switch {
	case math.IsNaN(v):
		return 1, "NaN alpha replaced with opaque 1", true
	case math.IsInf(v, 1):
		return 1, "+Inf alpha clamped to 1", true
	case math.IsInf(v, -1):
		return 0, "-Inf alpha clamped to 0", true
	case v < 0:
		return 0, "negative alpha clamped to 0", true
	case v > 1:
		return 1, "alpha above 1 clamped to 1", true
	default:
		return v, "", false
	}
}
