package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

const hysteresis = 0.15

func defaultLevels() []Level {
	return []Level{
		{Name: "LOD0 高模", MaxSSE: 4, Color: "#237804"},
		{Name: "LOD1 中模", MaxSSE: 12, Color: "#d48806"},
		{Name: "LOD2 低模", MaxSSE: 32, Color: "#cf1322"},
		{Name: "LOD3 代理", MaxSSE: math.Inf(1), Color: "#531dab"},
	}
}

func main() {
	levels := defaultLevels()
	cam := Camera{ViewportH: 1080, FovY: 60 * math.Pi / 180}
	const geoErr = 0.5    // 高模简化引入的几何误差（世界单位）
	const worldSize = 4.0 // 物体尺寸（世界单位）

	// 让阈值距离落在 LOD0/LOD1 边界上：geoErr/dist*proj = 4px
	baseDist := geoErr / 4 * cam.ProjFactor()
	sc := Scenario{
		Frames:   240,
		BaseDist: baseDist,
		DriftAmp: baseDist * 0.18,
		Periods:  3,
		Jitter:   baseDist * 0.05,
		SettleAt: 200,
		Seed:     42,
	}

	frames, events, naiveSwitches := Run(levels, cam, geoErr, worldSize, sc)

	var b strings.Builder
	b.WriteString(pageHead)
	b.WriteString(`<h1>LOD 迟滞选级报告</h1>`)
	fmt.Fprintf(&b, `<p>视口 %.0fpx / FOV %.0f°，迟滞区间 ±%.0f%%。`+
		`朴素选级切换 <b class="bad">%d</b> 次，迟滞选级切换 <b class="ok">%d</b> 次。</p>`,
		cam.ViewportH, cam.FovY*180/math.Pi, hysteresis*100, naiveSwitches, len(events))
	b.WriteString(renderLegend(levels))
	b.WriteString(`<h2>抖动路径（距离）</h2>`)
	b.WriteString(renderDistChart(frames, sc))
	b.WriteString(`<h2>屏幕误差与切换点</h2>`)
	b.WriteString(renderSSEChart(frames, levels, hysteresis))
	b.WriteString(`<h2>LOD 事件表（迟滞选级）</h2>`)
	b.WriteString(renderEventTable(events, levels))
	b.WriteString(`<h2>连续帧缩略图（预览色块）</h2>`)
	b.WriteString(renderThumbs(frames, levels, 4))
	b.WriteString(`</body></html>`)

	if err := os.WriteFile("report.html", []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	last := frames[len(frames)-1]
	fmt.Printf("frames=%d naiveSwitches=%d hystSwitches=%d finalLOD=%s dist=%.2f (start %.2f)\n",
		len(frames), naiveSwitches, len(events), levels[last.HystLOD].Name, last.Dist, frames[0].Dist)
	fmt.Println("报告已生成: report.html")
}

const pageHead = `<!DOCTYPE html><html lang="zh"><head><meta charset="utf-8">
<title>LOD 迟滞选级报告</title><style>
body{font-family:system-ui,sans-serif;margin:24px;color:#222}
h1{font-size:20px}h2{font-size:15px;margin:18px 0 6px}
table{border-collapse:collapse;font-size:13px}
th,td{border:1px solid #ddd;padding:4px 10px;text-align:left}
th{background:#f0f0f0}
.chip{display:inline-block;color:#fff;border-radius:3px;padding:1px 8px;font-size:12px;margin-right:6px}
.legend{margin:8px 0}
.bad{color:#cf1322}.ok{color:#237804}
.thumbrow{display:flex;align-items:flex-end;gap:2px;margin:6px 0;overflow-x:auto;padding-bottom:4px}
.rowlabel{width:150px;font-size:12px;color:#555;flex:none;align-self:center}
.thumb{display:flex;flex-direction:column;align-items:center;justify-content:flex-end;height:76px;flex:none}
.block{border-radius:2px;box-shadow:0 0 1px #0006}
.cap{font-size:9px;color:#888}
svg{display:block;margin:4px 0}
</style></head><body>
`
