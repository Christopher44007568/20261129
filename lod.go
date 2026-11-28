package main

import "math"

// Level 描述一个 LOD 层级：MaxSSE 是该层级可接受的最大屏幕空间误差（像素）。
// 层级 0 最精细，编号越大越粗糙。
type Level struct {
	Name   string
	MaxSSE float64
	Color  string
}

// Camera 提供把几何误差投影为屏幕空间误差所需的参数。
type Camera struct {
	ViewportH float64 // 视口高度（像素）
	FovY      float64 // 垂直视场角（弧度）
}

// ProjFactor 返回投影系数：屏幕像素 = 世界尺寸 / 距离 * ProjFactor。
func (c Camera) ProjFactor() float64 {
	return c.ViewportH / (2 * math.Tan(c.FovY/2))
}

// ScreenError 计算几何误差在屏幕上占的像素数。
func (c Camera) ScreenError(geoErr, dist float64) float64 {
	if dist <= 0 {
		return math.Inf(1)
	}
	return geoErr / dist * c.ProjFactor()
}

// ScreenSize 计算物体在屏幕上的投影尺寸（像素）。
func (c Camera) ScreenSize(worldSize, dist float64) float64 {
	if dist <= 0 {
		return math.Inf(1)
	}
	return worldSize / dist * c.ProjFactor()
}

// NaiveLevel 每帧独立选级：取满足 sse <= MaxSSE 的最精细层级。
// 误差在阈值附近抖动时会来回切换，产生弹出（popping）。
func NaiveLevel(levels []Level, sse float64) int {
	for i, l := range levels {
		if sse <= l.MaxSSE {
			return i
		}
	}
	return len(levels) - 1
}

// HysteresisSelector 在朴素阈值两侧加迟滞死区：
//   - 误差超过当前层级上限的 (1+h) 倍才升级到更精细层级；
//   - 误差低于下一更粗糙层级上限的 (1-h) 倍才降级。
//
// 误差不变或仅在死区内抖动时，选级保持不变。
type HysteresisSelector struct {
	Levels []Level
	H      float64 // 迟滞半宽，例如 0.15 表示 ±15%
	Cur    int
}

func NewHysteresisSelector(levels []Level, h float64, startSSE float64) *HysteresisSelector {
	return &HysteresisSelector{
		Levels: levels,
		H:      h,
		Cur:    NaiveLevel(levels, startSSE),
	}
}

// Update 输入新一帧的屏幕误差，返回 (层级, 是否发生切换)。
func (s *HysteresisSelector) Update(sse float64) (int, bool) {
	changed := false
	// 误差超过当前层级上限 (1+h) 倍：切换到更粗糙层级。
	for s.Cur < len(s.Levels)-1 && sse > s.Levels[s.Cur].MaxSSE*(1+s.H) {
		s.Cur++
		changed = true
	}
	// 误差低于相邻精细层级上限 (1-h) 倍：切回更精细层级。
	for s.Cur > 0 && sse <= s.Levels[s.Cur-1].MaxSSE*(1-s.H) {
		s.Cur--
		changed = true
	}
	return s.Cur, changed
}
