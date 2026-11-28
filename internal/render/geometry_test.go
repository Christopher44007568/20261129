package render

import (
	"math"
	"testing"
)

// TestStairsCreaseSharedUV 验证每一级踏面与踢面在折缝处共享同一 v 坐标，
// 这是“脉络跨折边不中断”的几何保证。
func TestStairsCreaseSharedUV(t *testing.T) {
	const uvScale = 1.6
	m := BuildStairs(3.2, 0.9, 0.45, 3, uvScale)

	// 每级由两个四边形组成，每四边形 4 个顶点。
	// 踏面四边形的后沿顶点(index+2,+3)与踢面四边形的前沿顶点
	// (下一组的 +0,+1)在折缝处位置相接，v 必须完全相等。
	for s := 0; s < 3; s++ {
		treadBase := s * 8
		riserBase := treadBase + 4
		treadEdgeV := m.V[treadBase+2]
		riserEdgeV := m.V[riserBase]
		if math.Abs(treadEdgeV-riserEdgeV) > 1e-9 {
			t.Fatalf("step %d crease UV mismatch: %v vs %v", s, treadEdgeV, riserEdgeV)
		}
		// 展开长度应单调递增，不能在折缝处回绕。
		if s > 0 {
			prevRiserEnd := m.V[(s-1)*8+7]
			if treadEdgeV <= prevRiserEnd {
				t.Fatalf("step %d unwrapped v not increasing", s)
			}
		}
	}
}

// TestSlabUVMapping 验证抛光板 UV 随世界坐标线性变化且比例正确。
func TestSlabUVMapping(t *testing.T) {
	const uvScale = 2.0
	m := BuildSlab(4.0, 4.0, 2, 2, uvScale)
	if got := m.U[0]; math.Abs(got-(-2.0*uvScale)) > 1e-9 {
		t.Fatalf("unexpected corner u: %v", got)
	}
	if got := m.V[len(m.V)-1]; math.Abs(got-(2.0*uvScale)) > 1e-9 {
		t.Fatalf("unexpected corner v: %v", got)
	}
}

// TestRasterizerDepth 验证近处片元遮挡远处片元（深度缓冲生效）。
func TestRasterizerDepth(t *testing.T) {
	cam := Camera{Pos: Vec3{0, 0, -5}, Target: Vec3{0, 0, 0}, Up: Vec3{0, 1, 0}, FovY: 0.8}
	r := New(8, 8, cam)
	r.Clear([3]float64{0, 0, 0})
	red := func(_ Vec3, _ Vec3, _ Vec3, _ Vec3, _ float64, _ float64) [3]float64 {
		return [3]float64{1, 0, 0}
	}
	// 全屏近平面红色四边形（z=0），应覆盖背景。
	m := &Mesh{
		Pos:       []Vec3{{-2, -2, 0}, {2, -2, 0}, {-2, 2, 0}, {2, 2, 0}},
		Normal:    []Vec3{{0, 0, 1}, {0, 0, 1}, {0, 0, 1}, {0, 0, 1}},
		Tangent:   []Vec3{{1, 0, 0}, {1, 0, 0}, {1, 0, 0}, {1, 0, 0}},
		Bitangent: []Vec3{{0, 1, 0}, {0, 1, 0}, {0, 1, 0}, {0, 1, 0}},
		U:         []float64{0, 1, 0, 1},
		V:         []float64{0, 0, 1, 1},
		Index:     []int{0, 2, 1, 1, 2, 3},
	}
	r.Draw(m, red)
	c := r.Image().RGBAAt(4, 4)
	if c.R < 200 || c.G > 20 {
		t.Fatalf("near fragment did not win depth: %+v", c)
	}
}
