package obj

import (
	"fmt"
)

const (
	geomEpsilon = 1e-10
	uvEpsilon   = 1e-12
)

// IssueKind identifies a repairable triangle problem.
type IssueKind string

const (
	IssueDegenerate IssueKind = "degenerate"
	IssueWinding    IssueKind = "winding"
	IssueNormal     IssueKind = "normal"
	IssueUV         IssueKind = "uv"
)

// TriangleAudit records the original and repaired corner order.
type TriangleAudit struct {
	Index         int         `json:"index"`
	FaceIndex     int         `json:"faceIndex"`
	Line          int         `json:"line"`
	OriginalRefs  [3]Ref      `json:"originalRefs"`
	CorrectedRefs [3]Ref      `json:"correctedRefs"`
	Issues        []IssueKind `json:"issues,omitempty"`
	Degenerate    bool        `json:"degenerate,omitempty"`
	WindingFixed  bool        `json:"windingFixed,omitempty"`
	NormalFixed   bool        `json:"normalFixed,omitempty"`
	UVFixed       bool        `json:"uvFixed,omitempty"`
}

// Stats is the compact audit summary shown in the UI and report.
type Stats struct {
	Vertices          int `json:"vertices"`
	Faces             int `json:"faces"`
	Triangles         int `json:"triangles"`
	Degenerate        int `json:"degenerate"`
	WindingIssues     int `json:"windingIssues"`
	NormalIssues      int `json:"normalIssues"`
	UVIssues          int `json:"uvIssues"`
	Fixed             int `json:"fixed"`
	UVIslands         int `json:"uvIslands"`
	MirroredUVIslands int `json:"mirroredUvIslands"`
	MixedUVIslands    int `json:"mixedUvIslands"`
}

// UVIsland describes one connected texture chart. A wholly mirrored island is
// valid and is deliberately not "corrected" to positive handedness.
type UVIsland struct {
	Index      int     `json:"index"`
	Triangles  int     `json:"triangles"`
	SignedArea float64 `json:"signedArea"`
	Handedness string  `json:"handedness"`
	Mirrored   bool    `json:"mirrored"`
	Mixed      bool    `json:"mixed"`
	Fixed      int     `json:"fixed"`
}

// Audit is the complete result of analyzing one OBJ.
type Audit struct {
	Original     *Mesh           `json:"-"`
	Corrected    *Mesh           `json:"-"`
	Triangles    []TriangleAudit `json:"triangles"`
	Stats        Stats           `json:"stats"`
	UVIslands    []UVIsland      `json:"uvIslands,omitempty"`
	Warnings     []string        `json:"warnings,omitempty"`
	CorrectedOBJ string          `json:"-"`
	normals      []Vec3
	extraNormals []Vec3
}

type workTriangle struct {
	Triangle
	originalRefs [3]Ref
	geoNormal    Vec3
	area         float64
	degenerate   bool
	normalHint   Vec3
	hintCount    int
	flip         bool
	normalFixed  bool
	uvFixed      bool
}

// Analyze triangulates the OBJ, repairs inconsistent winding, supplied normal
// directions, and locally inverted UV triangles while preserving mirrored UV
// islands as a whole.
func Analyze(mesh *Mesh) *Audit {
	a := &Audit{Original: mesh}
	a.Warnings = append(a.Warnings, mesh.Warnings...)
	source := mesh.Triangulate()
	work := make([]workTriangle, len(source))
	for i, tri := range source {
		work[i] = workTriangle{Triangle: tri, originalRefs: tri.Refs}
		a.measure(&work[i])
	}

	a.correctWinding(work)
	for i := range work {
		a.measure(&work[i])
	}
	a.correctNormals(work)
	a.correctUV(work)

	a.Corrected = a.buildCorrected(work)
	a.fillAudit(work)
	return a
}

func (a *Audit) measure(t *workTriangle) {
	m := a.Original
	n := t.GeometricNormal(m)
	t.area = n.Length() * 0.5
	t.degenerate = n.Length() <= geomEpsilon
	t.geoNormal = normalize(n)

	var hint Vec3
	t.hintCount = 0
	for _, ref := range t.Refs {
		if ref.VN < 0 || ref.VN >= len(m.Normals) {
			continue
		}
		nv := m.Normals[ref.VN]
		if nv.Length() > geomEpsilon {
			hint = hint.Add(nv.Normalize())
			t.hintCount++
		}
	}
	t.normalHint = normalize(hint)
}

func (a *Audit) flipTriangle(t *workTriangle) {
	t.Refs[1], t.Refs[2] = t.Refs[2], t.Refs[1]
	t.flip = !t.flip
	a.measure(t)
}

func (a *Audit) fillAudit(work []workTriangle) {
	a.Stats.Vertices = len(a.Original.Vertices)
	a.Stats.Faces = len(a.Original.Faces)
	a.Stats.Triangles = len(work)
	a.Triangles = make([]TriangleAudit, len(work))

	for i, t := range work {
		item := TriangleAudit{
			Index: i, FaceIndex: t.FaceIndex, Line: t.Line,
			OriginalRefs: t.originalRefs, CorrectedRefs: t.Refs,
			Degenerate: t.degenerate, WindingFixed: t.flip,
			NormalFixed: t.normalFixed, UVFixed: t.uvFixed,
		}
		if t.degenerate {
			item.Issues = append(item.Issues, IssueDegenerate)
			a.Stats.Degenerate++
		}
		if t.flip {
			item.Issues = append(item.Issues, IssueWinding)
			a.Stats.WindingIssues++
		}
		if t.normalFixed {
			item.Issues = append(item.Issues, IssueNormal)
			a.Stats.NormalIssues++
		}
		if t.uvFixed {
			item.Issues = append(item.Issues, IssueUV)
			a.Stats.UVIssues++
		}
		if len(item.Issues) > 0 && !t.degenerate {
			a.Stats.Fixed++
		}
		a.Triangles[i] = item
	}
}

func (a *Audit) buildCorrected(work []workTriangle) *Mesh {
	out := a.Original.Clone()
	if len(a.normals) == 0 {
		a.normals = append([]Vec3(nil), a.Original.Normals...)
	}
	out.Normals = append(append([]Vec3(nil), a.normals...), a.extraNormals...)
	out.Faces = make([]Face, 0, len(work))
	for _, t := range work {
		out.Faces = append(out.Faces, Face{
			Refs: []Ref{t.Refs[0], t.Refs[1], t.Refs[2]},
			Line: t.Line, Object: t.Object, Group: t.Group,
			Material: t.Material, Smoothing: t.Smoothing,
		})
	}
	return out
}

func signedVolume(tris []Triangle, mesh *Mesh, flips []bool) float64 {
	var volume float64
	for i, tri := range tris {
		a := tri.Position(mesh, 0)
		b := tri.Position(mesh, 1)
		c := tri.Position(mesh, 2)
		if flips[i] {
			b, c = c, b
		}
		volume += a.Dot(b.Cross(c)) / 6
	}
	return volume
}

func (a *Audit) warningf(format string, args ...any) {
	a.Warnings = append(a.Warnings, fmt.Sprintf(format, args...))
}
