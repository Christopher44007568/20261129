package marble

import (
	"math"
	"testing"
)

// TestFieldContinuous 验证材料场在任意位置都不会出现跳变：
// 颜色、Mask、高度在小步长下必须平滑变化（场由连续噪声与软函数构成）。
func TestFieldContinuous(t *testing.T) {
	f := New(42)
	var maxColorJump, maxHeightJump float64
	const steps = 2000
	prev := f.Eval(0, 0)
	for i := 1; i <= steps; i++ {
		// 极小步长沿斜线采样：连续场在步长趋于零时跳变也应趋于零。
		u := float64(i) * 0.0005
		v := 0.37 * u
		cur := f.Eval(u, v)
		for k := 0; k < 3; k++ {
			if j := math.Abs(cur.Color[k] - prev.Color[k]); j > maxColorJump {
				maxColorJump = j
			}
		}
		if j := math.Abs(cur.Height - prev.Height); j > maxHeightJump {
			maxHeightJump = j
		}
		prev = cur
	}
	if maxColorJump > 0.02 {
		t.Fatalf("color jump too large: %v", maxColorJump)
	}
	if maxHeightJump > 0.01 {
		t.Fatalf("height jump too large: %v", maxHeightJump)
	}
}

// TestNoAbruptVeinEnding 模拟台阶折缝：折边两侧表面朝向不同，但共享同一
// 材料参数坐标。沿“展开长度”跨过折缝时，Mask 与颜色必须连续，脉络不能
// 在不连续处突然停止。
func TestNoAbruptVeinEnding(t *testing.T) {
	f := New(7)
	const creaseV = 2.0 // 折缝对应的材料 v 坐标
	const eps = 1e-4
	a := f.Eval(0.83, creaseV-eps) // 踏面一侧
	b := f.Eval(0.83, creaseV+eps) // 踢面一侧（同一材料点）
	if math.Abs(a.Mask-b.Mask) > 1e-3 {
		t.Fatalf("vein mask breaks at crease: %v vs %v", a.Mask, b.Mask)
	}
	for k := 0; k < 3; k++ {
		if math.Abs(a.Color[k]-b.Color[k]) > 1e-3 {
			t.Fatalf("color breaks at crease channel %d: %v vs %v", k, a.Color[k], b.Color[k])
		}
	}
	if math.Abs(a.Height-b.Height) > 1e-3 {
		t.Fatalf("height breaks at crease: %v vs %v", a.Height, b.Height)
	}
}

// TestColorAndHeightTrackSamePath 颜色与凹凸必须沿同一路径变化：
// Mask 增大（进入脉络）时颜色应同步变暗，高度也应同步下凹。
func TestColorAndHeightTrackSamePath(t *testing.T) {
	f := New(99)
	// 取一条采样路径，比较 Mask 与颜色、高度的协同变化方向。
	var darkCorr, heightCorr int
	var n int
	prev := f.Eval(0, 0)
	for i := 1; i < 200; i++ {
		cur := f.Eval(float64(i)*0.08, float64(i)*0.05)
		dMask := cur.Mask - prev.Mask
		dLum := (cur.Color[0]+cur.Color[1]+cur.Color[2])/3 -
			(prev.Color[0]+prev.Color[1]+prev.Color[2])/3
		dH := cur.Height - prev.Height
		if math.Abs(dMask) > 1e-4 {
			n++
			if dMask*dLum < 0 {
				darkCorr++
			}
			if dMask*dH < 0 {
				heightCorr++
			}
		}
		prev = cur
	}
	if n == 0 || float64(darkCorr)/float64(n) < 0.8 {
		t.Fatalf("color does not track mask: %d/%d", darkCorr, n)
	}
	if float64(heightCorr)/float64(n) < 0.8 {
		t.Fatalf("height does not track mask: %d/%d", heightCorr, n)
	}
}

// TestNormalUnitLength 确保凹凸法线始终归一化，可直接用于光照。
func TestNormalUnitLength(t *testing.T) {
	f := New(123)
	for _, p := range [][2]float64{{0, 0}, {1.2, -3.4}, {-2.1, 0.7}, {3.0, 3.0}} {
		nx, ny, nz := f.Normal(p[0], p[1], 0.05, 1.0)
		l := math.Sqrt(nx*nx + ny*ny + nz*nz)
		if math.Abs(l-1.0) > 1e-9 {
			t.Fatalf("normal not unit at %v: len=%v", p, l)
		}
	}
}
