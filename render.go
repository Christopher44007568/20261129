package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Renderer 负责骨架树与权重图的文本渲染，支持缺陷高亮。
type Renderer struct {
	w       io.Writer
	Color   bool
	Bad     map[int]bool         // 缺陷骨骼
	Reasons map[int][]DefectKind // 每根骨骼的缺陷类别
	First   int                  // 循环首个冲突节点，-1 表示无
	Index   map[string]int
}

func NewRenderer(w io.Writer, s *Skeleton, rep *Report, color bool) *Renderer {
	r := &Renderer{w: w, Color: color, Bad: rep.BadBones, First: -1,
		Reasons: map[int][]DefectKind{}, Index: map[string]int{}}
	r.Index, _ = s.boneIndex()
	for _, d := range rep.Defects {
		for _, b := range d.Bones {
			r.Reasons[b] = append(r.Reasons[b], d.Kind)
		}
		if d.Kind == DefectCycle && r.First == -1 {
			r.First = d.FirstConflict
		}
	}
	return r
}

func (r *Renderer) red(s string) string {
	if r.Color {
		return "\x1b[31;1m" + s + "\x1b[0m"
	}
	return s
}

func (r *Renderer) green(s string) string {
	if r.Color {
		return "\x1b[32m" + s + "\x1b[0m"
	}
	return s
}

// label 生成骨骼显示名，缺陷骨骼红色高亮并附缺陷标记。
func (r *Renderer) label(i int, name string) string {
	if !r.Bad[i] {
		return name
	}
	tags := []string{}
	seen := map[DefectKind]bool{}
	for _, k := range r.Reasons[i] {
		if seen[k] {
			continue
		}
		seen[k] = true
		tags = append(tags, string(k))
	}
	mark := "✗ " + name + " [" + strings.Join(tags, ",") + "]"
	if i == r.First {
		mark += " <= 首个冲突节点"
	}
	return r.red(mark)
}

// RenderTree 以 ASCII 树渲染骨架。循环边以 "~~>" 虚线标出。
func (r *Renderer) RenderTree(s *Skeleton) {
	children := map[int][]int{}
	var roots []int
	for i, b := range s.Bones {
		if b.Parent == "" {
			roots = append(roots, i)
			continue
		}
		if p, ok := r.Index[b.Parent]; ok {
			children[p] = append(children[p], i)
		} else {
			roots = append(roots, i) // 缺父的骨按根显示
		}
	}
	fmt.Fprintln(r.w, "骨架树:")
	if len(roots) == 0 {
		fmt.Fprintln(r.w, "  (无根骨骼：全部陷入循环)")
	}
	onPath := map[int]bool{}
	var walk func(i int, prefix string, last bool)
	walk = func(i int, prefix string, last bool) {
		conn := "├── "
		if last {
			conn = "└── "
		}
		fmt.Fprintf(r.w, "%s%s%s\n", prefix, conn, r.label(i, s.Bones[i].Name))
		if onPath[i] {
			fmt.Fprintf(r.w, "%s    %s\n", prefix, r.red("~~> 循环回边，停止展开"))
			return
		}
		next := prefix
		if last {
			next += "    "
		} else {
			next += "│   "
		}
		onPath[i] = true
		kids := children[i]
		for k, c := range kids {
			walk(c, next, k == len(kids)-1)
		}
		delete(onPath, i)
	}
	for k, rt := range roots {
		walk(rt, "", k == len(roots)-1)
	}
	// 陷入循环、无法从根到达的骨骼单独列出
	reached := map[int]bool{}
	var mark func(i int)
	mark = func(i int) {
		if reached[i] {
			return
		}
		reached[i] = true
		for _, c := range children[i] {
			mark(c)
		}
	}
	for _, rt := range roots {
		mark(rt)
	}
	for i := range s.Bones {
		if !reached[i] {
			fmt.Fprintf(r.w, "  %s %s\n", r.red("不可达(循环):"), r.label(i, s.Bones[i].Name))
		}
	}
}

// RenderWeights 渲染影响权重图：每行一个顶点，每列一根骨骼，
// 单元格为权重条；缺陷骨骼的列头与单元格高亮。
func (r *Renderer) RenderWeights(s *Skeleton, maxRows int) {
	fmt.Fprintln(r.w, "影响权重图:")
	if len(s.Vertices) == 0 {
		fmt.Fprintln(r.w, "  (无顶点数据)")
		return
	}
	// 汇总每根骨骼的影响
	type infl struct {
		total float64
		count int
	}
	summary := map[string]*infl{}
	for _, v := range s.Vertices {
		for _, w := range v.Weights {
			si, ok := summary[w.Bone]
			if !ok {
				si = &infl{}
				summary[w.Bone] = si
			}
			si.total += w.Weight
			si.count++
		}
	}
	names := make([]string, 0, len(summary))
	for n := range summary {
		names = append(names, n)
	}
	sort.Strings(names)

	// 列头
	header := "  顶点\\骨骼 "
	for _, n := range names {
		cell := fmt.Sprintf("%-12s", trunc(n, 12))
		if bi, ok := r.Index[n]; ok && r.Bad[bi] {
			cell = r.red(cell)
		} else if _, ok := r.Index[n]; !ok {
			cell = r.red(cell) // 权重引用了未知骨骼
		}
		header += cell
	}
	fmt.Fprintln(r.w, header)

	rows := len(s.Vertices)
	if maxRows > 0 && rows > maxRows {
		rows = maxRows
	}
	for vi := 0; vi < rows; vi++ {
		wm := map[string]float64{}
		for _, w := range s.Vertices[vi].Weights {
			wm[w.Bone] += w.Weight
		}
		line := fmt.Sprintf("  %-9d ", vi)
		for _, n := range names {
			cell := bar(wm[n])
			if bi, ok := r.Index[n]; ok && r.Bad[bi] && wm[n] > 0 {
				cell = r.red(cell)
			}
			line += cell
		}
		fmt.Fprintln(r.w, line)
	}
	if rows < len(s.Vertices) {
		fmt.Fprintf(r.w, "  ... 其余 %d 个顶点省略\n", len(s.Vertices)-rows)
	}

	// 汇总
	fmt.Fprintln(r.w, "  骨骼影响汇总:")
	for _, n := range names {
		si := summary[n]
		line := fmt.Sprintf("    %-16s 顶点数=%-4d 总权重=%.3f %s", n, si.count, si.total, r.green(barStr(si.total/float64(max(si.count, 1)), 20)))
		if bi, ok := r.Index[n]; ok && r.Bad[bi] {
			line = r.red(line)
		}
		fmt.Fprintln(r.w, line)
	}
}

// bar 将 0..1 的权重渲染为 12 宽单元格。
func bar(w float64) string {
	if w <= 0 {
		return "·           "
	}
	return fmt.Sprintf("%-12s", barStr(w, 8)+fmt.Sprintf(" %.2f", w))
}

func barStr(w float64, width int) string {
	if w > 1 {
		w = 1
	}
	n := int(w*float64(width) + 0.5)
	return strings.Repeat("█", n) + strings.Repeat("░", width-n)
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
