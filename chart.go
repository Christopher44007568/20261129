package main

import (
	"fmt"
	"math"
	"strings"
)

// chart 把一组标量序列画成 SVG 折线图，并叠加阈值线与迟滞死区色带。
type chart struct {
	W, H     int
	PadL     float64
	PadR     float64
	PadT     float64
	PadB     float64
	Min, Max float64
}

func newChart(w, h int, min, max float64) chart {
	span := max - min
	return chart{W: w, H: h, PadL: 52, PadR: 12, PadT: 10, PadB: 22,
		Min: min - span*0.06, Max: max + span*0.06}
}

func (c chart) x(i, n int) float64 {
	return c.PadL + float64(i)/float64(n-1)*(float64(c.W)-c.PadL-c.PadR)
}

func (c chart) y(v float64) float64 {
	t := (v - c.Min) / (c.Max - c.Min)
	return c.PadT + (1-t)*(float64(c.H)-c.PadT-c.PadB)
}

func (c chart) polyline(vals []float64, color string, width float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<polyline fill="none" stroke="%s" stroke-width="%.1f" points="`, color, width)
	for i, v := range vals {
		fmt.Fprintf(&b, "%.1f,%.1f ", c.x(i, len(vals)), c.y(v))
	}
	b.WriteString(`"/>`)
	return b.String()
}

// band 绘制 [lo, hi] 的迟滞死区色带。
func (c chart) band(lo, hi float64, fill string) string {
	y1, y2 := c.y(hi), c.y(lo)
	return fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		c.PadL, y1, float64(c.W)-c.PadL-c.PadR, math.Max(y2-y1, 0.5), fill)
}

func (c chart) hline(v float64, color, label string, dash bool) string {
	y := c.y(v)
	d := ""
	if dash {
		d = ` stroke-dasharray="5 4"`
	}
	return fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1"%s/>`+
		`<text x="4" y="%.1f" font-size="10" fill="%s">%s</text>`,
		c.PadL, y, float64(c.W)-c.PadR, y, color, d, y+3, color, label)
}

func (c chart) dot(i, n int, v float64, color string, r float64) string {
	return fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s"/>`,
		c.x(i, n), c.y(v), r, color)
}

func (c chart) frame(title string) string {
	return fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="none" stroke="#ccc"/>`+
		`<text x="%.1f" y="%.1f" font-size="11" fill="#333">%s</text>`,
		c.PadL, c.PadT, float64(c.W)-c.PadL-c.PadR, float64(c.H)-c.PadT-c.PadB,
		c.PadL, c.PadT-2+10, title)
}

// renderSSEChart 绘制屏幕误差抖动路径：阈值线、迟滞死区、朴素/迟滞切换点。
func renderSSEChart(frames []Frame, levels []Level, h float64) string {
	maxSSE := 0.0
	vals := make([]float64, len(frames))
	for i, f := range frames {
		vals[i] = f.SSE
		if f.SSE > maxSSE {
			maxSSE = f.SSE
		}
	}
	c := newChart(960, 300, 0, math.Max(maxSSE, levels[0].MaxSSE*(1+h)*1.1))
	var b strings.Builder
	fmt.Fprintf(&b, `<svg width="%d" height="%d" xmlns="http://www.w3.org/2000/svg" style="background:#fafafa">`, c.W, c.H)
	b.WriteString(c.frame("屏幕空间误差 SSE（像素）随帧变化 — 抖动路径"))
	for _, l := range levels[:len(levels)-1] {
		if l.MaxSSE*(1-h) > c.Max {
			continue // 阈值超出当前可视范围，不绘制
		}
		b.WriteString(c.band(l.MaxSSE*(1-h), l.MaxSSE*(1+h), "rgba(255,180,0,0.12)"))
		b.WriteString(c.hline(l.MaxSSE, "#d48806", fmt.Sprintf("%s 阈值 %.1f", l.Name, l.MaxSSE), true))
	}
	b.WriteString(c.polyline(vals, "#1677ff", 1.6))
	n := len(frames)
	for i, f := range frames {
		if i > 0 && frames[i-1].NaiveLOD != f.NaiveLOD {
			b.WriteString(c.dot(i, n, f.SSE, "#cf1322", 3))
		}
		if f.HystSwitch {
			b.WriteString(c.dot(i, n, f.SSE, "#237804", 4.5))
		}
	}
	b.WriteString(`<text x="60" y="290" font-size="10" fill="#cf1322">● 朴素切换</text>`)
	b.WriteString(`<text x="150" y="290" font-size="10" fill="#237804">● 迟滞切换</text>`)
	b.WriteString(`<text x="240" y="290" font-size="10" fill="#d48806">■ 黄色带 = 迟滞死区（带内不切换）</text>`)
	b.WriteString(`</svg>`)
	return b.String()
}
