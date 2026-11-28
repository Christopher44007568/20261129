package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Bone 描述一根骨骼。Local 为相对父骨骼的局部绑定矩阵（行主序 4x4），
// InverseBind 为逆绑定矩阵。Parent 为空串表示根骨骼。
type Bone struct {
	Name        string      `json:"name"`
	Parent      string      `json:"parent"`
	Local       [16]float64 `json:"local"`
	InverseBind [16]float64 `json:"inverseBind"`
}

// Weight 是单个顶点对某根骨骼的蒙皮权重。
type Weight struct {
	Bone   string  `json:"bone"`
	Weight float64 `json:"weight"`
}

// Vertex 仅保留蒙皮所需信息。
type Vertex struct {
	Weights []Weight `json:"weights"`
}

// Skeleton 是待校验的骨架资产。
type Skeleton struct {
	Bones    []Bone   `json:"bones"`
	Vertices []Vertex `json:"vertices"`
}

// LoadSkeleton 从 JSON 文件读取骨架。
func LoadSkeleton(path string) (*Skeleton, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sk Skeleton
	if err := json.Unmarshal(data, &sk); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", path, err)
	}
	return &sk, nil
}

// Save 将骨架写回 JSON 文件。
func (s *Skeleton) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// boneIndex 建立骨名到索引的映射；重名时保留首个并记录重复项。
func (s *Skeleton) boneIndex() (map[string]int, map[string][]int) {
	first := make(map[string]int, len(s.Bones))
	dups := make(map[string][]int)
	for i, b := range s.Bones {
		if _, ok := first[b.Name]; ok {
			dups[b.Name] = append(dups[b.Name], i)
			continue
		}
		first[b.Name] = i
	}
	return first, dups
}

// GlobalBind 计算骨骼的全局绑定矩阵：沿父链累乘局部矩阵。
// 遇到循环或缺失父级时返回 false。
func (s *Skeleton) GlobalBind(idx int, index map[string]int) ([16]float64, bool) {
	chain := [][16]float64{}
	seen := map[int]bool{}
	cur := idx
	for {
		if seen[cur] {
			return Identity(), false
		}
		seen[cur] = true
		b := s.Bones[cur]
		chain = append(chain, b.Local)
		if b.Parent == "" {
			break
		}
		p, ok := index[b.Parent]
		if !ok {
			return Identity(), false
		}
		cur = p
	}
	// chain 顺序为叶到根，需反向累乘：root * ... * leaf
	g := Identity()
	for i := len(chain) - 1; i >= 0; i-- {
		g = Mul(g, chain[i])
	}
	return g, true
}
