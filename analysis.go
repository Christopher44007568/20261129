package main

import (
	"math"
	"sort"
)

// ObjectReport holds per-object diagnostics.
type ObjectReport struct {
	Object       *Object
	Empty        bool
	Helper       bool
	RawMin       Vec3 // bbox of all vertices
	RawMax       Vec3
	Outliers     []int // indices of outlier vertices
	EffMin       Vec3  // bbox excluding outliers ("real silhouette")
	EffMax       Vec3
	AbnormalBBox bool // raw bbox hugely exceeds the robust scene scale
}

// SceneReport is the full diagnostic result.
type SceneReport struct {
	Objects  []*ObjectReport
	NaiveMin Vec3 // bbox of every vertex in the scene (buggy framing input)
	NaiveMax Vec3
	FrameMin Vec3 // robust framing bbox: no helpers, no outliers, no empties
	FrameMax Vec3
}

func medianOf(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// findOutliers flags vertices whose distance from the coordinate-wise
// median is anomalous via a median/MAD robust z-score. A single stray
// vertex cannot shift the median, so it is never treated as silhouette.
func findOutliers(verts []Vec3) []int {
	n := len(verts)
	if n < 4 {
		return nil
	}
	xs := make([]float64, n)
	ys := make([]float64, n)
	zs := make([]float64, n)
	for i, v := range verts {
		xs[i], ys[i], zs[i] = v.X, v.Y, v.Z
	}
	center := Vec3{medianOf(xs), medianOf(ys), medianOf(zs)}

	dist := make([]float64, n)
	for i, v := range verts {
		dist[i] = v.Dist(center)
	}
	med := medianOf(dist)
	dev := make([]float64, n)
	for i, d := range dist {
		dev[i] = math.Abs(d - med)
	}
	mad := medianOf(dev)
	threshold := med + math.Max(8*mad, 0.25*med+1e-9)

	var out []int
	for i, d := range dist {
		if d > threshold {
			out = append(out, i)
		}
	}
	return out
}

func bboxOf(verts []Vec3, skip map[int]bool) (Vec3, Vec3, bool) {
	min := Vec3{math.Inf(1), math.Inf(1), math.Inf(1)}
	max := Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	ok := false
	for i, v := range verts {
		if skip[i] {
			continue
		}
		min, max = minVec(min, v), maxVec(max, v)
		ok = true
	}
	return min, max, ok
}

// abnormalBBoxDiagMultiplier flags objects whose raw bbox diagonal
// exceeds the robust framing diagonal by this factor.
const abnormalBBoxDiagMultiplier = 3.0

// AnalyzeScene computes per-object diagnostics and the robust framing box.
func AnalyzeScene(s *Scene) *SceneReport {
	rep := &SceneReport{
		NaiveMin: Vec3{math.Inf(1), math.Inf(1), math.Inf(1)},
		NaiveMax: Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)},
		FrameMin: Vec3{math.Inf(1), math.Inf(1), math.Inf(1)},
		FrameMax: Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)},
	}
	naiveOK, frameOK := false, false

	for _, obj := range s.Objects {
		or := &ObjectReport{Object: obj, Helper: obj.Helper}
		rep.Objects = append(rep.Objects, or)

		if len(obj.Vertices) == 0 {
			or.Empty = true
			continue
		}
		or.RawMin, or.RawMax, _ = bboxOf(obj.Vertices, nil)
		rep.NaiveMin, rep.NaiveMax = minVec(rep.NaiveMin, or.RawMin), maxVec(rep.NaiveMax, or.RawMax)
		naiveOK = true

		or.Outliers = findOutliers(obj.Vertices)
		skip := make(map[int]bool, len(or.Outliers))
		for _, i := range or.Outliers {
			skip[i] = true
		}
		effMin, effMax, ok := bboxOf(obj.Vertices, skip)
		if !ok { // every vertex was an outlier: fall back to raw box
			effMin, effMax, ok = or.RawMin, or.RawMax, true
		}
		or.EffMin, or.EffMax = effMin, effMax

		if !obj.Helper {
			rep.FrameMin, rep.FrameMax = minVec(rep.FrameMin, effMin), maxVec(rep.FrameMax, effMax)
			frameOK = true
		}
	}

	if !frameOK {
		rep.FrameMin, rep.FrameMax = rep.NaiveMin, rep.NaiveMax
	}
	if frameOK {
		frameDiag := rep.FrameMin.Dist(rep.FrameMax)
		if frameDiag > 1e-9 {
			for _, or := range rep.Objects {
				if or.Empty || or.Helper {
					continue
				}
				if or.RawMin.Dist(or.RawMax) > abnormalBBoxDiagMultiplier*frameDiag {
					or.AbnormalBBox = true
				}
			}
		}
	}
	_ = naiveOK
	return rep
}
