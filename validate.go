package main

import (
	"fmt"
	"sort"
	"strings"
)

// DefectKind 缺陷类别。
type DefectKind string

const (
	DefectDuplicateName  DefectKind = "duplicate-name"
	DefectMissingParent  DefectKind = "missing-parent"
	DefectMultipleRoots  DefectKind = "multiple-roots"
	DefectCycle          DefectKind = "cycle"
	DefectBadInverseBind DefectKind = "bad-inverse-bind"
	DefectUnknownWeight  DefectKind = "unknown-weight-bone"
)

// Defect 描述一处骨骼缺陷。Bones 为涉及的骨骼索引，
// FirstConflict 仅循环缺陷使用，指向循环链中首个冲突节点。
type Defect struct {
	Kind          DefectKind
	Bones         []int
	FirstConflict int
	Message       string
}

// Report 汇总校验结果。
type Report struct {
	Defects   []Defect
	BadBones  map[int]bool // 缺陷骨骼集合，用于高亮
	Globals   map[int][16]float64
	RootCount int
}

const ibmTolerance = 1e-6

// Validate 执行全部检查：父子拓扑（多根/缺父/循环）、重复骨名、逆绑定矩阵。
func Validate(s *Skeleton) *Report {
	rep := &Report{BadBones: map[int]bool{}, Globals: map[int][16]float64{}}
	index, dups := s.boneIndex()

	// 1. 重复骨名
	names := make([]string, 0, len(dups))
	for name := range dups {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		involved := append([]int{index[name]}, dups[name]...)
		rep.add(Defect{Kind: DefectDuplicateName, Bones: involved, FirstConflict: -1,
			Message: fmt.Sprintf("骨名 %q 重复出现 %d 次（索引 %v）", name, len(involved), involved)})
	}

	// 2. 父级引用缺失
	for i, b := range s.Bones {
		if b.Parent == "" {
			continue
		}
		if _, ok := index[b.Parent]; !ok {
			rep.add(Defect{Kind: DefectMissingParent, Bones: []int{i}, FirstConflict: -1,
				Message: fmt.Sprintf("骨骼 %q 的父级 %q 不存在", b.Name, b.Parent)})
		}
	}

	// 3. 根数量（多根会破坏单一骨架树假设）
	var roots []int
	for i, b := range s.Bones {
		if b.Parent == "" {
			roots = append(roots, i)
		}
	}
	rep.RootCount = len(roots)
	if len(roots) > 1 {
		names := make([]string, len(roots))
		for k, r := range roots {
			names[k] = s.Bones[r].Name
		}
		rep.add(Defect{Kind: DefectMultipleRoots, Bones: roots, FirstConflict: -1,
			Message: fmt.Sprintf("检测到 %d 个根骨骼: %s", len(roots), strings.Join(names, ", "))})
	}

	// 4. 循环父链：沿父链向上走，路径内重逢即环，重逢点即首个冲突节点
	rep.addCycles(s, index)

	// 5. 逆绑定矩阵：IBM 应等于全局绑定矩阵的逆，且可逆
	rep.checkInverseBind(s, index)

	// 6. 权重引用了不存在的骨骼
	for vi, v := range s.Vertices {
		for _, w := range v.Weights {
			if _, ok := index[w.Bone]; !ok {
				rep.add(Defect{Kind: DefectUnknownWeight, FirstConflict: -1,
					Message: fmt.Sprintf("顶点 %d 的权重引用了不存在的骨骼 %q", vi, w.Bone)})
			}
		}
	}
	return rep
}

func (r *Report) add(d Defect) {
	r.Defects = append(r.Defects, d)
	for _, b := range d.Bones {
		r.BadBones[b] = true
	}
}

// addCycles 用三色标记找环；path 内重逢点即首个冲突节点。
func (r *Report) addCycles(s *Skeleton, index map[string]int) {
	const (
		white = 0 // 未访问
		gray  = 1 // 在当前链上
		black = 2 // 已确认无环
	)
	color := make([]int, len(s.Bones))
	reported := map[int]bool{}
	for start := range s.Bones {
		if color[start] != white {
			continue
		}
		var path []int
		cur := start
		for cur != -1 && color[cur] == white {
			color[cur] = gray
			path = append(path, cur)
			p := s.Bones[cur].Parent
			if p == "" {
				cur = -1
			} else if pi, ok := index[p]; ok {
				cur = pi
			} else {
				cur = -1 // 缺父已由 missing-parent 报告
			}
		}
		if cur >= 0 && color[cur] == gray {
			// cur 是环上首个被再次遇到的节点 => 首个冲突节点
			pos := 0
			for k, n := range path {
				if n == cur {
					pos = k
					break
				}
			}
			cycle := append([]int{}, path[pos:]...)
			if !reported[cur] {
				reported[cur] = true
				names := make([]string, len(cycle))
				for k, n := range cycle {
					names[k] = s.Bones[n].Name
				}
				r.add(Defect{Kind: DefectCycle, Bones: cycle, FirstConflict: cur,
					Message: fmt.Sprintf("循环父链 %s -> %s，首个冲突节点: %q（索引 %d）",
						strings.Join(names, " -> "), names[0], s.Bones[cur].Name, cur)})
			}
		}
		for _, n := range path {
			color[n] = black
		}
	}
}

// checkInverseBind 校验 IBM ≈ inverse(globalBind) 且行列式非零。
// 全局矩阵无法计算（环/缺父）的骨骼记为缺陷，因为蒙皮矩阵同样失效。
func (r *Report) checkInverseBind(s *Skeleton, index map[string]int) {
	for i, b := range s.Bones {
		g, ok := s.GlobalBind(i, index)
		if !ok {
			if !r.BadBones[i] {
				r.add(Defect{Kind: DefectBadInverseBind, Bones: []int{i}, FirstConflict: -1,
					Message: fmt.Sprintf("骨骼 %q 的全局绑定矩阵不可达（父链断裂或成环）", b.Name)})
			}
			continue
		}
		r.Globals[i] = g
		if Det(b.InverseBind) == 0 {
			r.add(Defect{Kind: DefectBadInverseBind, Bones: []int{i}, FirstConflict: -1,
				Message: fmt.Sprintf("骨骼 %q 的逆绑定矩阵奇异（det=0）", b.Name)})
			continue
		}
		inv, _ := Inverse(g)
		if !AlmostEqual(b.InverseBind, inv, ibmTolerance) {
			r.add(Defect{Kind: DefectBadInverseBind, Bones: []int{i}, FirstConflict: -1,
				Message: fmt.Sprintf("骨骼 %q 的逆绑定矩阵与全局绑定矩阵不互逆", b.Name)})
		}
	}
}
