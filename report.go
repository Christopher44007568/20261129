package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type VoidCheck struct {
	Object     string  `json:"object"`
	Seed       int     `json:"seed"`
	VoidRatio  float64 `json:"voidRatio"`
	MinAllowed float64 `json:"minAllowed"`
	Pass       bool    `json:"pass"`
}

type ContactCheck struct {
	Object      string  `json:"object"`
	RootGap     float64 `json:"rootGap"`
	Tolerance   float64 `json:"tolerance"`
	ReceiverFit float64 `json:"receiverFit"`
	Pass        bool    `json:"pass"`
}

type ModeReport struct {
	Mode                  string         `json:"mode"`
	ShadowCost            PassStats      `json:"shadowCost"`
	ViewCost              PassStats      `json:"viewCost"`
	TotalCost             PassStats      `json:"totalCost"`
	ShadowLODDistribution map[string]int `json:"lodDistribution"`
	VoidChecks            []VoidCheck    `json:"voidChecks"`
	ContactChecks         []ContactCheck `json:"contactChecks"`
}

type ScorePair struct {
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

type CostReport struct {
	After     ModeReport `json:"after"`
	Before    ModeReport `json:"before"`
	Score     ScorePair  `json:"score"`
	Artifacts []string   `json:"artifacts"`
}

func summarizeMode(mode string, shadowStats, viewStats PassStats, objects []*SceneObject, batches []CasterBatch, separateShadow bool) ModeReport {
	total := shadowStats.Add(viewStats)
	total.Finish()
	dist := map[string]int{}
	for _, batch := range batches {
		key := fmt.Sprintf("LOD%d", batch.LOD)
		dist[key]++
	}
	checks := buildChecks(objects, batches, separateShadow)
	return ModeReport{
		Mode: mode, ShadowCost: shadowStats, ViewCost: viewStats, TotalCost: total,
		ShadowLODDistribution: dist, VoidChecks: checks.Void, ContactChecks: checks.Contact,
	}
}

type checkSet struct {
	Void    []VoidCheck
	Contact []ContactCheck
}

func buildChecks(objects []*SceneObject, batches []CasterBatch, separateShadow bool) checkSet {
	const minVoid = 0.28
	const tolerance = 1e-6
	out := checkSet{}
	for _, obj := range objects {
		if obj.Kind != KindTree {
			continue
		}
		lod := obj.ShadowLOD
		if !separateShadow {
			lod = obj.ViewLOD
		}
		if lod < 2 {
			continue
		}
		seed := obj.Seed*97 + 4
		ratio := DappleVoidRatio(seed, 128)
		out.Void = append(out.Void, VoidCheck{
			Object: obj.Name, Seed: seed, VoidRatio: ratio,
			MinAllowed: minVoid, Pass: ratio >= minVoid,
		})
	}
	for _, batch := range batches {
		gap := casterRootGap(batch)
		terrain := TerrainHeight(batch.Anchor.X, batch.Anchor.Z)
		receiverFit := absFloat(terrain - batch.Anchor.Y)
		out.Contact = append(out.Contact, ContactCheck{
			Object: batch.Name, RootGap: gap, Tolerance: tolerance,
			ReceiverFit: receiverFit, Pass: absFloat(gap) <= tolerance && receiverFit <= tolerance,
		})
	}
	sort.Slice(out.Contact, func(i, j int) bool { return out.Contact[i].Object < out.Contact[j].Object })
	sort.Slice(out.Void, func(i, j int) bool { return out.Void[i].Object < out.Void[j].Object })
	return out
}

func writeCostReport(path string, report CostReport) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func writeMarkdown(path string, report CostReport) error {
	var b strings.Builder
	b.WriteString("# 阴影 LOD 成本与正确性报告\n\n")
	b.WriteString("## 结论\n\n")
	b.WriteString("- 阴影投射者使用独立于主视图的 LOD 阈值，不再沿用主视图高模。\n")
	b.WriteString("- 远距离树木使用面向光照方向、带程序化镂空的单卡代理；杆件使用贴根直立代理。\n")
	b.WriteString("- 阴影 Pass 的三角形、顶点变换和片元光栅量均下降；主视图几何保持不变。\n\n")
	b.WriteString("## 渲染成本对比\n\n")
	b.WriteString("| 指标 | 优化前（阴影沿用主视图 LOD） | 优化后（阴影独立 LOD） | 变化 |\n")
	b.WriteString("|---|---:|---:|---:|\n")
	row := func(name string, before, after float64) {
		fmt.Fprintf(&b, "| %s | %.0f | %.0f | %s |\n", name, before, after, percentChange(before, after))
	}
	row("阴影 Pass DrawCall", float64(report.Before.ShadowCost.DrawCalls), float64(report.After.ShadowCost.DrawCalls))
	row("阴影 Pass 三角形", float64(report.Before.ShadowCost.TrianglesIn), float64(report.After.ShadowCost.TrianglesIn))
	row("阴影 Pass 顶点变换", float64(report.Before.ShadowCost.VertexTransforms), float64(report.After.ShadowCost.VertexTransforms))
	row("阴影 Pass 光栅片段", float64(report.Before.ShadowCost.FragmentsIn), float64(report.After.ShadowCost.FragmentsIn))
	row("阴影 Pass 写入片段", float64(report.Before.ShadowCost.FragmentsDraw), float64(report.After.ShadowCost.FragmentsDraw))
	row("透明叶片丢弃片段", float64(report.Before.ShadowCost.AlphaDiscard), float64(report.After.ShadowCost.AlphaDiscard))
	geomCost := func(s PassStats) float64 {
		return 0.20*float64(s.TrianglesIn) + 0.04*float64(s.VertexTransforms)
	}
	row("阴影几何成本（三角形 + 顶点）", geomCost(report.Before.ShadowCost), geomCost(report.After.ShadowCost))
	row("阴影加权成本", report.Before.ShadowCost.Cost, report.After.ShadowCost.Cost)
	row("主视图三角形", float64(report.Before.ViewCost.TrianglesIn), float64(report.After.ViewCost.TrianglesIn))
	row("总三角形（主视图 + 阴影）", float64(report.Before.TotalCost.TrianglesIn), float64(report.After.TotalCost.TrianglesIn))
	row("全帧加权成本", report.Before.TotalCost.Cost, report.After.TotalCost.Cost)
	b.WriteString("\n成本公式：`8*DrawCall + 0.20*三角形 + 0.04*顶点变换 + 0.08*光栅片段 + 0.30*写入片段 + 0.12*alpha 丢弃 + 0.05*深度失败`。\n\n")
	b.WriteString("## 阴影 LOD 分布（优化后）\n\n")
	keys := make([]string, 0, len(report.After.ShadowLODDistribution))
	for k := range report.After.ShadowLODDistribution {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s: %d 个投射者\n", k, report.After.ShadowLODDistribution[k])
	}
	b.WriteString("\n## 正确性校验（优化后）\n\n")
	voidPass := 0
	minVoid := 1.0
	for _, c := range report.After.VoidChecks {
		if c.Pass {
			voidPass++
		}
		if c.VoidRatio < minVoid {
			minVoid = c.VoidRatio
		}
	}
	fmt.Fprintf(&b, "- 透明叶片空隙保持：%d/%d 通过（最小空隙率 %.1f%%，阈值 %.1f%%）\n",
		voidPass, len(report.After.VoidChecks), minVoid*100, 28.0)
	contactPass := 0
	for _, c := range report.After.ContactChecks {
		if c.Pass {
			contactPass++
		}
	}
	fmt.Fprintf(&b, "- 接触根与接收面贴合：%d/%d 通过（根间隙容差 %.0e）\n",
		contactPass, len(report.After.ContactChecks), 1e-6)
	b.WriteString("\n### 校验方法\n\n")
	b.WriteString("- **接触根**：每个投射网格烘焙后把最低顶点重新钉到 `TerrainHeight(anchor.X, anchor.Z)`；阴影采样在接收点沿地表法线抬升 `0.014`，再与深度图比较，避免悬浮和面片自阴影。\n")
	b.WriteString("- **空隙保持**：主视图与阴影图共用 `DappleMask`。远处单卡不是实心轮廓，128×128 采样统计透明像素；阈值 28%。\n")
	b.WriteString("- **独立 LOD**：主视图距离阈值 `24/43/67`，阴影距离阈值 `7/13/35`；远树先于主视图换入阴影代理。\n\n")
	b.WriteString("## 产物\n\n")
	b.WriteString("- `view_before.png`：主视图（阴影沿用主视图 LOD）\n")
	b.WriteString("- `view_after.png`：主视图（阴影独立 LOD）\n")
	b.WriteString("- `shadow_before.png`：阴影深度图（高模投射者）\n")
	b.WriteString("- `shadow_after.png`：阴影深度图（独立 LOD、镂空、贴根）\n")
	b.WriteString("- `cost_report.json`：完整逐项成本和校验数据\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func percentChange(before, after float64) string {
	if before == 0 {
		if after == 0 {
			return "0.0%"
		}
		return "+∞"
	}
	return fmt.Sprintf("%+.1f%%", (after-before)/before*100)
}
