package server

import (
	"math"

	"objcheck/internal/obj"
)

// View is a compact indexed mesh description consumed by the canvas renderer.
type View struct {
	Positions          [][3]float64 `json:"positions"`
	UVs                [][2]float64 `json:"uvs,omitempty"`
	OriginalTriangles  [][3]int     `json:"originalTriangles"`
	CorrectedTriangles [][3]int     `json:"correctedTriangles"`
	OriginalUV         [][3]int     `json:"originalUv"`
	CorrectedUV        [][3]int     `json:"correctedUv"`
	IssueMask          []int        `json:"issueMask"`
	Bounds             Bounds       `json:"bounds"`
}

// Bounds is the normalized framing information shared by all three views.
type Bounds struct {
	Center [3]float64 `json:"center"`
	Radius float64    `json:"radius"`
}

const (
	maskDegenerate = 1 << iota
	maskWinding
	maskNormal
	maskUV
)

// AnalyzeResponse is returned by the audit API.
type AnalyzeResponse struct {
	Name         string              `json:"name"`
	Stats        obj.Stats           `json:"stats"`
	UVIslands    []obj.UVIsland      `json:"uvIslands"`
	Warnings     []string            `json:"warnings"`
	Triangles    []obj.TriangleAudit `json:"triangles"`
	View         View                `json:"view"`
	CorrectedOBJ string              `json:"correctedObj"`
}

func buildView(a *obj.Audit) View {
	v := View{
		Positions:          make([][3]float64, len(a.Original.Vertices)),
		UVs:                make([][2]float64, len(a.Original.TexCoords)),
		OriginalTriangles:  make([][3]int, len(a.Triangles)),
		CorrectedTriangles: make([][3]int, len(a.Triangles)),
		OriginalUV:         make([][3]int, len(a.Triangles)),
		CorrectedUV:        make([][3]int, len(a.Triangles)),
		IssueMask:          make([]int, len(a.Triangles)),
	}
	for i, p := range a.Original.Vertices {
		v.Positions[i] = [3]float64{p.X, p.Y, p.Z}
	}
	for i, uv := range a.Original.TexCoords {
		v.UVs[i] = [2]float64{uv.X, uv.Y}
	}
	for i, tri := range a.Triangles {
		v.OriginalTriangles[i] = refsToIndices(tri.OriginalRefs)
		v.CorrectedTriangles[i] = refsToIndices(tri.CorrectedRefs)
		v.OriginalUV[i] = uvIndices(tri.OriginalRefs)
		v.CorrectedUV[i] = uvIndices(tri.CorrectedRefs)
		for _, kind := range tri.Issues {
			switch kind {
			case obj.IssueDegenerate:
				v.IssueMask[i] |= maskDegenerate
			case obj.IssueWinding:
				v.IssueMask[i] |= maskWinding
			case obj.IssueNormal:
				v.IssueMask[i] |= maskNormal
			case obj.IssueUV:
				v.IssueMask[i] |= maskUV
			}
		}
	}
	v.Bounds = boundsOf(v.Positions)
	return v
}

func refsToIndices(refs [3]obj.Ref) [3]int {
	return [3]int{refs[0].V, refs[1].V, refs[2].V}
}

func uvIndices(refs [3]obj.Ref) [3]int {
	return [3]int{refs[0].VT, refs[1].VT, refs[2].VT}
}

func boundsOf(points [][3]float64) Bounds {
	if len(points) == 0 {
		return Bounds{}
	}
	min, max := points[0], points[0]
	for _, p := range points[1:] {
		for k := 0; k < 3; k++ {
			min[k] = math.Min(min[k], p[k])
			max[k] = math.Max(max[k], p[k])
		}
	}
	var center [3]float64
	for k := 0; k < 3; k++ {
		center[k] = (min[k] + max[k]) * 0.5
	}
	radius := 0.0
	for _, p := range points {
		d := math.Hypot(math.Hypot(p[0]-center[0], p[1]-center[1]), p[2]-center[2])
		radius = math.Max(radius, d)
	}
	if radius < 1e-9 {
		radius = 1
	}
	return Bounds{Center: center, Radius: radius}
}
