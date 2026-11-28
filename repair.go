package main

import "fmt"

// SyntheticRoot 是修复多根/循环/缺父时挂接用的合成根名称。
const SyntheticRoot = "Armature"

// RepairResult 记录修复动作，供报告展示。
type RepairResult struct {
	Actions []string
}

func (r *RepairResult) log(format string, args ...any) {
	r.Actions = append(r.Actions, fmt.Sprintf(format, args...))
}

// Repair 修复层级缺陷。核心约束：任何重设父级的操作都不得改变
// 骨骼的全局绑定矩阵（绑定姿态）。做法是新父级的全局矩阵为单位阵
// （合成根），或按 local' = inv(parentGlobal) * global 重算局部矩阵。
func Repair(s *Skeleton) *RepairResult {
	res := &RepairResult{}
	index, dups := s.boneIndex()

	// 1. 重复骨名：追加序号重命名，引用不变（仍指向首个同名骨）
	for name, idxs := range dups {
		for k, i := range idxs {
			newName := fmt.Sprintf("%s#%d", name, k+2)
			res.log("重命名重复骨骼 %q（索引 %d）-> %q", name, i, newName)
			s.Bones[i].Name = newName
		}
	}

	// 2. 必要时补合成根（多根 / 循环 / 缺父都需要挂接点）
	needRoot := false
	roots := []int{}
	for i, b := range s.Bones {
		if b.Parent == "" {
			roots = append(roots, i)
		} else if _, ok := index[b.Parent]; !ok {
			needRoot = true
		}
	}
	if len(roots) != 1 || needRoot || hasCycle(s, index) {
		needRoot = true
	}
	if needRoot {
		if _, exists := index[SyntheticRoot]; !exists {
			s.Bones = append(s.Bones, Bone{
				Name: SyntheticRoot, Parent: "",
				Local: Identity(), InverseBind: Identity(),
			})
			res.log("添加合成根 %q（单位局部矩阵，不影响任何绑定姿态）", SyntheticRoot)
		}
		index, _ = s.boneIndex()
	}

	// 3. 多根：全部挂到合成根下。新父级全局矩阵为单位阵，
	//    局部矩阵保持不变即可保证全局绑定矩阵不变。
	if len(roots) > 1 {
		for _, i := range roots {
			s.Bones[i].Parent = SyntheticRoot
			res.log("根骨骼 %q 挂接到 %q（局部矩阵不变，绑定姿态不变）", s.Bones[i].Name, SyntheticRoot)
		}
	}

	// 4. 缺失父级：挂到合成根，局部矩阵不变
	for i, b := range s.Bones {
		if b.Parent == "" || b.Name == SyntheticRoot {
			continue
		}
		if _, ok := index[b.Parent]; !ok {
			res.log("骨骼 %q 的父级 %q 缺失，挂接到 %q（局部矩阵不变）", b.Name, b.Parent, SyntheticRoot)
			s.Bones[i].Parent = SyntheticRoot
		}
	}

	// 5. 循环：在首个冲突节点的入边处断开，断点骨骼挂到合成根。
	//    循环内骨骼的全局绑定矩阵原本无定义，保留各自局部矩阵是
	//    最小改动解；循环外骨骼的全局矩阵完全不受影响。
	for {
		index, _ = s.boneIndex()
		cycle, first := findCycle(s, index)
		if cycle == nil {
			break
		}
		detach := cycle[len(cycle)-1] // 父指针指回首个冲突节点的骨骼
		res.log("断开循环：首个冲突节点 %q，将 %q（索引 %d）的父级 %q 改为 %q",
			s.Bones[first].Name, s.Bones[detach].Name, detach, s.Bones[detach].Parent, SyntheticRoot)
		s.Bones[detach].Parent = SyntheticRoot
	}

	// 6. 逆绑定矩阵：层级合法后重算 IBM = inverse(globalBind)
	index, _ = s.boneIndex()
	for i, b := range s.Bones {
		g, ok := s.GlobalBind(i, index)
		if !ok {
			continue
		}
		inv, _ := Inverse(g)
		if !AlmostEqual(b.InverseBind, inv, ibmTolerance) {
			s.Bones[i].InverseBind = inv
			res.log("重算骨骼 %q 的逆绑定矩阵为 inverse(globalBind)", b.Name)
		}
	}

	// 7. 权重清理：剔除指向不存在骨骼的权重并归一化，
	//    否则蒙皮矩阵加权求和会被污染。此操作不影响绑定姿态。
	for vi, v := range s.Vertices {
		kept := v.Weights[:0]
		removed := 0
		sum := 0.0
		for _, w := range v.Weights {
			if _, ok := index[w.Bone]; !ok {
				removed++
				continue
			}
			kept = append(kept, w)
			sum += w.Weight
		}
		if removed > 0 {
			res.log("顶点 %d 剔除 %d 个未知骨骼权重", vi, removed)
		}
		if sum > 0 && (sum < 1-1e-6 || sum > 1+1e-6) {
			for k := range kept {
				kept[k].Weight /= sum
			}
			res.log("顶点 %d 权重归一化（原总和 %.4f）", vi, sum)
		}
		s.Vertices[vi].Weights = kept
	}
	return res
}

// hasCycle 判断当前层级是否存在循环父链。
func hasCycle(s *Skeleton, index map[string]int) bool {
	c, _ := findCycle(s, index)
	return c != nil
}

// findCycle 返回一个循环（路径顺序，从首个冲突节点开始）及首个冲突节点索引。
func findCycle(s *Skeleton, index map[string]int) ([]int, int) {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make([]int, len(s.Bones))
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
				cur = -1
			}
		}
		if cur >= 0 && color[cur] == gray {
			pos := 0
			for k, n := range path {
				if n == cur {
					pos = k
					break
				}
			}
			return append([]int{}, path[pos:]...), cur
		}
		for _, n := range path {
			color[n] = black
		}
	}
	return nil, -1
}
