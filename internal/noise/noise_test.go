package noise

import (
	"math"
	"testing"
)

// TestDeterministic 同一坐标与种子必须始终得到相同值（颜色与凹凸共享
// 采样路径的基础），且结果落在 [0,1]。
func TestDeterministic(t *testing.T) {
	for _, p := range [][2]float64{{0, 0}, {1.7, -2.3}, {10.4, 9.1}} {
		a := Value(p[0], p[1], 5)
		b := Value(p[0], p[1], 5)
		if a != b {
			t.Fatalf("value noise not deterministic: %v vs %v", a, b)
		}
		if a < 0 || a > 1 {
			t.Fatalf("value noise out of range: %v", a)
		}
	}
}

// TestFBMRangeAndSmoothness FBM 应保持在 [0,1]，且相邻采样平滑。
func TestFBMRangeAndSmoothness(t *testing.T) {
	prev := FBM(0, 0, 5, 1)
	var maxJump float64
	for i := 1; i < 500; i++ {
		x := float64(i) * 0.01
		cur := FBM(x, x*0.5, 5, 1)
		if cur < 0 || cur > 1 {
			t.Fatalf("FBM out of range: %v", cur)
		}
		maxJump = math.Max(maxJump, math.Abs(cur-prev))
		prev = cur
	}
	if maxJump > 0.05 {
		t.Fatalf("FBM not smooth enough: %v", maxJump)
	}
}

// TestRidgedRange 脊状噪声必须在 [0,1] 内，便于直接作为裂纹强度。
func TestRidgedRange(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := Ridged(float64(i)*0.13, float64(i)*0.07, 4, 3)
		if v < 0 || v > 1 {
			t.Fatalf("ridged out of range at %d: %v", i, v)
		}
	}
}

// TestDifferentSeeds 不同种子应产生不同序列，避免不同尺度噪声同相对齐。
func TestDifferentSeeds(t *testing.T) {
	if Value(3.1, 2.7, 1) == Value(3.1, 2.7, 2) {
		t.Fatal("different seeds produced identical value")
	}
}
