package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"vcolorcheck/internal/check"
	"vcolorcheck/internal/colorspace"
)

type jsonReport struct {
	MeshName           string         `json:"mesh"`
	Declared           string         `json:"declaredColorSpace"`
	Assumed            string         `json:"assumedColorSpace"`
	Expected           string         `json:"expectedColorSpace,omitempty"`
	DeclarationMissing bool           `json:"declarationMissing"`
	Mislabeled         bool           `json:"mislabeled"`
	TotalVertices      int            `json:"totalVertices"`
	IssueVertices      int            `json:"issueVertices"`
	Counts             map[string]int `json:"counts"`
	Issues             []jsonIssue    `json:"issues"`
	Transparent        []jsonIssue    `json:"transparentVertices"`
}

type jsonIssue struct {
	Vertex      int            `json:"vertex"`
	Kinds       string         `json:"kinds"`
	RGB         [3]jsonChannel `json:"rgb"`
	Alpha       jsonChannel    `json:"alpha"`
	BlendedRGBA string         `json:"blendedRGBA,omitempty"`
}

type jsonChannel struct {
	Raw    float64 `json:"raw"`
	Fixed  float64 `json:"fixed"`
	Reason string  `json:"reason,omitempty"`
}

func writeJSONReport(path string, rep *check.Report) error {
	out := jsonReport{
		MeshName:           rep.MeshName,
		Declared:           rep.Declared.String(),
		Assumed:            rep.Assumed.String(),
		Expected:           optionalSpace(rep.Expected),
		DeclarationMissing: rep.DeclarationMissing,
		Mislabeled:         rep.Mislabeled,
		TotalVertices:      rep.TotalVertices,
		IssueVertices:      rep.IssueVertices,
		Counts: map[string]int{
			"range":      rep.Counts[check.Range],
			"alpha":      rep.Counts[check.Alpha],
			"colorspace": rep.Counts[check.ColorSpace],
		},
		Issues:      make([]jsonIssue, 0, len(rep.Issues)),
		Transparent: make([]jsonIssue, 0, len(rep.Transparent)),
	}
	for _, is := range rep.Issues {
		ji := jsonIssue{
			Vertex: is.Vertex,
			Kinds:  is.Kinds.String(),
			Alpha: jsonChannel{
				Raw: sanitizeJSON(is.Alpha.Raw), Fixed: is.Alpha.Fixed, Reason: is.Alpha.Reason,
			},
		}
		for c := 0; c < 3; c++ {
			ji.RGB[c] = jsonChannel{
				Raw:    sanitizeJSON(is.RGB[c].Raw),
				Fixed:  is.RGB[c].Fixed,
				Reason: is.RGB[c].Reason,
			}
		}
		if is.Alpha.Fixed < 1 {
			ji.BlendedRGBA = check.BlendedHex(is.BlendedNRGBA)
		}
		out.Issues = append(out.Issues, ji)
	}
	for _, is := range rep.Transparent {
		ji := jsonIssue{
			Vertex: is.Vertex,
			Kinds:  is.Kinds.String(),
			Alpha: jsonChannel{
				Raw: sanitizeJSON(is.Alpha.Raw), Fixed: is.Alpha.Fixed, Reason: is.Alpha.Reason,
			},
		}
		ji.BlendedRGBA = check.BlendedHex(is.BlendedNRGBA)
		out.Transparent = append(out.Transparent, ji)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// sanitizeJSON turns NaN/Inf into null-compatible sentinel numbers; the
// text report keeps the spelled-out form. JSON has no NaN literal.
func sanitizeJSON(v float64) float64 {
	switch {
	case math.IsNaN(v):
		return -9999
	case math.IsInf(v, 1):
		return 9999
	case math.IsInf(v, -1):
		return -9998
	default:
		return v
	}
}

func optionalSpace(s colorspace.Space) string {
	if s == colorspace.Unknown {
		return ""
	}
	return s.String()
}

func writeTextReport(path string, rep *check.Report) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	printf(w, "vertex color report: %s\n", rep.MeshName)
	printf(w, "declared color space : %s\n", rep.Declared.String())
	printf(w, "assumed color space  : %s\n", rep.Assumed)
	if rep.DeclarationMissing {
		printf(w, "declaration          : MISSING - sRGB assumed, every vertex flagged\n")
	}
	if rep.Mislabeled {
		printf(w, "declaration          : MISLABELED - expected %s\n", rep.Expected)
	}
	printf(w, "vertices total/flagged: %d / %d\n", rep.TotalVertices, rep.IssueVertices)
	printf(w, "range=%d alpha=%d colorspace=%d\n\n",
		rep.Counts[check.Range], rep.Counts[check.Alpha], rep.Counts[check.ColorSpace])

	for _, is := range rep.Issues {
		printf(w, "vertex %d [%s]\n", is.Vertex, is.Kinds)
		names := [3]string{"R", "G", "B"}
		for c := 0; c < 3; c++ {
			if is.RGB[c].Reason != "" {
				printf(w, "  %s: %s -> %.4f (%s)\n", names[c],
					numToken(is.RGB[c].Raw), is.RGB[c].Fixed, is.RGB[c].Reason)
			}
		}
		if is.Alpha.Reason != "" {
			printf(w, "  A: %s -> %.4f (%s)\n",
				numToken(is.Alpha.Raw), is.Alpha.Fixed, is.Alpha.Reason)
		}
		if is.Alpha.Fixed < 1 {
			printf(w, "  final blended display color: %s\n", check.BlendedHex(is.BlendedNRGBA))
		}
	}
	if len(rep.Transparent) > 0 {
		printf(w, "\ntransparent vertices (final blended over checkerboard):\n")
		for _, is := range rep.Transparent {
			printf(w, "  vertex %d alpha=%.4f -> %s\n",
				is.Vertex, is.Alpha.Fixed, check.BlendedHex(is.BlendedNRGBA))
		}
	}
	return w.Flush()
}

func printf(w *bufio.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

func numToken(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	default:
		return fmt.Sprintf("%.4f", v)
	}
}
