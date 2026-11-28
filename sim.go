package main

import (
	"math"
	"math/rand"
)

// Frame 记录一帧的模拟与选级结果。
type Frame struct {
	Index      int
	Dist       float64 // 相机到物体的距离
	SSE        float64 // 屏幕空间误差（像素）
	ScreenPx   float64 // 物体投影尺寸（像素）
	NaiveLOD   int
	HystLOD    int
	HystSwitch bool
}

// Event 记录一次迟滞选级的切换事件。
type Event struct {
	Frame  int
	From   int
	To     int
	SSE    float64
	Reason string
}

// Scenario 描述抖动路径：物体在阈值距离附近往复运动，最后回到原位。
type Scenario struct {
	Frames   int
	BaseDist float64 // 中心距离（使 SSE 恰好落在某条阈值附近）
	DriftAmp float64 // 慢速往复幅度
	Jitter   float64 // 每帧高频抖动幅度
	Periods  float64 // 归位前完成的往复周期数
	SettleAt int     // 从该帧起回到初始距离，验证结果稳定
	Seed     int64
}

// DistAt 返回第 i 帧的距离。第 0 帧与 SettleAt 之后都精确等于 BaseDist，
// 即物体最终回到原位；漂移在 [0, SettleAt) 内完成一个完整正弦周期。
func (s Scenario) DistAt(i int, rng *rand.Rand) float64 {
	if i == 0 || i >= s.SettleAt {
		return s.BaseDist
	}
	t := float64(i) / float64(s.SettleAt)
	drift := -s.DriftAmp * math.Sin(2*math.Pi*s.Periods*t)
	jitter := (rng.Float64()*2 - 1) * s.Jitter
	return s.BaseDist + drift + jitter
}

// Run 执行模拟，返回逐帧结果与迟滞切换事件表。
func Run(levels []Level, cam Camera, geoErr, worldSize float64, sc Scenario) ([]Frame, []Event, int) {
	rng := rand.New(rand.NewSource(sc.Seed))
	frames := make([]Frame, 0, sc.Frames)
	var events []Event
	naiveSwitches := 0

	var sel *HysteresisSelector
	prevNaive := -1
	for i := 0; i < sc.Frames; i++ {
		d := sc.DistAt(i, rng)
		sse := cam.ScreenError(geoErr, d)
		if sel == nil {
			sel = NewHysteresisSelector(levels, 0.15, sse)
		}
		naive := NaiveLevel(levels, sse)
		if prevNaive >= 0 && naive != prevNaive {
			naiveSwitches++
		}
		prevNaive = naive

		before := sel.Cur
		hyst, switched := sel.Update(sse)
		if switched {
			reason := "误差低于死区下沿，切回更精细层级"
			if hyst > before {
				reason = "误差超死区上沿，切换到更粗糙层级"
			}
			events = append(events, Event{Frame: i, From: before, To: hyst, SSE: sse, Reason: reason})
		}
		frames = append(frames, Frame{
			Index:      i,
			Dist:       d,
			SSE:        sse,
			ScreenPx:   cam.ScreenSize(worldSize, d),
			NaiveLOD:   naive,
			HystLOD:    hyst,
			HystSwitch: switched,
		})
	}
	return frames, events, naiveSwitches
}
