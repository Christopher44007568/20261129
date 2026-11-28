// Package noise 提供不依赖任何第三方库的确定性 2D 值噪声与分形工具。
// 所有函数都是纯函数：同一 (x, y, seed) 永远得到同一结果，方便在颜色、
// 高度、法线之间共享同一条采样路径。
package noise

import "math"

// hash 返回 [0,1) 内的确定性伪随机值。使用 uint32 混合，避免不同平台
// 上 rand 实现不一致的问题。
func hash(ix, iy int, seed uint32) float64 {
	h := uint32(ix)*374761393 + uint32(iy)*668265263 + seed*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffffff) / 4294967296.0
}

func smooth(t float64) float64 {
	// 五次平滑插值，保证一阶、二阶导数连续，扭曲场不会出现硬折痕。
	return t * t * t * (t*(t*6.0-15.0) + 10.0)
}

// Value 返回 (x,y) 处的平滑值噪声，结果范围约 [0,1]。
func Value(x, y float64, seed uint32) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)
	ix, iy := int(x0), int(y0)
	fx, fy := x-x0, y-y0

	v00 := hash(ix, iy, seed)
	v10 := hash(ix+1, iy, seed)
	v01 := hash(ix, iy+1, seed)
	v11 := hash(ix+1, iy+1, seed)

	u, v := smooth(fx), smooth(fy)
	top := v00 + (v10-v00)*u
	bot := v01 + (v11-v01)*u
	return top + (bot-top)*v
}

// FBM 是分形布朗运动：多个倍频叠加，每个倍频使用旋转过的采样域，
// 避免不同倍频的网格方向对齐。返回值约 [0,1]。
func FBM(x, y float64, octaves int, seed uint32) float64 {
	var sum, norm float64
	freq, amp := 1.0, 0.5
	// 固定的小角度旋转矩阵，逐倍频改变方向。
	cosA, sinA := math.Cos(0.47), math.Sin(0.47)
	for i := 0; i < octaves; i++ {
		rx := (x*cosA - y*sinA) * freq
		ry := (x*sinA + y*cosA) * freq
		sum += amp * Value(rx, ry, seed+uint32(i*101))
		norm += amp
		amp *= 0.5
		freq *= 2.02 // 略大于 2，弱化整数倍频带来的规则栅格感
	}
	return sum / norm
}

// Ridged 返回脊状分形，越靠近场中心（1-f 取反后的脊）数值越大。
// 结果范围约 [0,1]，适合生成尖锐裂纹而非圆滑团块。
func Ridged(x, y float64, octaves int, seed uint32) float64 {
	var sum, norm float64
	freq, amp := 1.0, 0.55
	for i := 0; i < octaves; i++ {
		n := Value(x*freq, y*freq, seed+uint32(i*173))
		ridge := 1.0 - math.Abs(2.0*n-1.0)
		ridge *= ridge
		sum += amp * ridge
		norm += amp
		amp *= 0.5
		freq *= 2.13
	}
	return sum / norm
}

// Rot2 把向量按 angle 旋转，方便给不同尺度的噪声域指定不同方向。
func Rot2(x, y, angle float64) (float64, float64) {
	c, s := math.Cos(angle), math.Sin(angle)
	return x*c - y*s, x*s + y*c
}
