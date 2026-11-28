package main

import (
	"fmt"
	"math"
	"strings"
)

// renderDistChart 绘制距离抖动路径（物体在阈值附近往复、最后回到原位）。
func renderDistChart(frames []Frame, sc Scenario) string {
	min, max := frames[0].Dist, frames[0].Dist
	vals := make([]float64, len(frames))
	for i, f := range frames {
		vals[i] = f.Dist
		if f.Dist < min {
			min = f.Dist
		}
		if f.Dist > max {
			max = f.Dist
		}
	}
	c := newChart(960, 180, min, max)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg width="%d" height="%d" xmlns="http://www.w3.org/2000/svg" style="background:#fafafa">`, c.W, c.H)
	b.WriteString(c.frame("相机-物体距离（世界单位）— 抖动路径，末段回到原位"))
	b.WriteString(c.hline(sc.BaseDist, "#999", fmt.Sprintf("阈值中心距离 %.1f", sc.BaseDist), true))
	b.WriteString(c.polyline(vals, "#722ed1", 1.4))
	settleX := c.x(sc.SettleAt, len(frames))
	fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#237804" stroke-dasharray="4 3"/>`+
		`<text x="%.1f" y="%.1f" font-size="10" fill="#237804">回到原位</text>`,
		settleX, c.PadT, settleX, float64(c.H)-c.PadB, settleX+4, c.PadT+12)
	b.WriteString(`</svg>`)
	return b.String()
}

// renderEventTable 渲染迟滞选级的事件表。
func renderEventTable(events []Event, levels []Level) string {
	var b strings.Builder
	b.WriteString(`<table><thead><tr><th>帧</th><th>从</th><th>到</th>` +
		`<th>SSE (px)</th><th>原因</th></tr></thead><tbody>`)
	if len(events) == 0 {
		b.WriteString(`<tr><td colspan="5">无切换事件</td></tr>`)
	}
	for _, e := range events {
		fmt.Fprintf(&b, `<tr><td>%d</td><td><span class="chip" style="background:%s">%s</span></td>`+
			`<td><span class="chip" style="background:%s">%s</span></td><td>%.2f</td><td>%s</td></tr>`,
			e.Frame, levels[e.From].Color, levels[e.From].Name,
			levels[e.To].Color, levels[e.To].Name, e.SSE, e.Reason)
	}
	b.WriteString(`</tbody></table>`)
	return b.String()
}

// renderThumbs 渲染连续帧缩略图：色块颜色 = LOD 预览色，尺寸 ∝ 投影像素。
// 每 pick 帧取一帧，两行分别展示朴素与迟滞选级，便于对比弹出。
func renderThumbs(frames []Frame, levels []Level, pick int) string {
	var b strings.Builder
	row := func(label string, lodOf func(Frame) int) {
		fmt.Fprintf(&b, `<div class="thumbrow"><div class="rowlabel">%s</div>`, label)
		for i := 0; i < len(frames); i += pick {
			f := frames[i]
			lv := levels[lodOf(f)]
			size := f.ScreenPx
			if size > 56 {
				size = 56
			}
			if size < 6 {
				size = 6
			}
			fmt.Fprintf(&b, `<div class="thumb" title="帧%d %s SSE=%.1f">`+
				`<div class="block" style="width:%.0fpx;height:%.0fpx;background:%s"></div>`+
				`<div class="cap">%d</div></div>`, f.Index, lv.Name, f.SSE, size, size, lv.Color, f.Index)
		}
		b.WriteString(`</div>`)
	}
	row("朴素选级（每帧重选）", func(f Frame) int { return f.NaiveLOD })
	row("迟滞选级（死区防抖）", func(f Frame) int { return f.HystLOD })
	return b.String()
}

// renderLegend 渲染 LOD 预览色块图例。
func renderLegend(levels []Level) string {
	var b strings.Builder
	b.WriteString(`<div class="legend">`)
	for _, l := range levels {
		cap := fmt.Sprintf("%.0fpx", l.MaxSSE)
		if math.IsInf(l.MaxSSE, 1) {
			cap = "∞"
		}
		fmt.Fprintf(&b, `<span class="chip" style="background:%s">%s ≤ %s</span>`, l.Color, l.Name, cap)
	}
	b.WriteString(`</div>`)
	return b.String()
}
