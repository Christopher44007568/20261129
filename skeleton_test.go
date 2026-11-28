package main

import (
	"math"
	"testing"
)

func loadBroken(t *testing.T) *Skeleton {
	t.Helper()
	sk, err := LoadSkeleton("testdata/broken_skeleton.json")
	if err != nil {
		t.Fatalf("加载示例骨架失败: %v", err)
	}
	return sk
}

func TestValidateDetectsAllDefectKinds(t *testing.T) {
	rep := Validate(loadBroken(t))
	want := map[DefectKind]bool{
		DefectDuplicateName:  false,
		DefectMissingParent:  false,
		DefectMultipleRoots:  false,
		DefectCycle:          false,
		DefectBadInverseBind: false,
		DefectUnknownWeight:  false,
	}
	for _, d := range rep.Defects {
		if _, ok := want[d.Kind]; ok {
			want[d.Kind] = true
		}
	}
	for kind, found := range want {
		if !found {
			t.Errorf("未检出缺陷类别 %s", kind)
		}
	}
}

func TestCycleFirstConflictNode(t *testing.T) {
	sk := loadBroken(t)
	rep := Validate(sk)
	var cyc *Defect
	for i := range rep.Defects {
		if rep.Defects[i].Kind == DefectCycle {
			cyc = &rep.Defects[i]
		}
	}
	if cyc == nil {
		t.Fatal("未检出循环")
	}
	if got := sk.Bones[cyc.FirstConflict].Name; got != "cyc_a" {
		t.Errorf("首个冲突节点 = %q, 期望 cyc_a", got)
	}
	if len(cyc.Bones) != 3 {
		t.Errorf("循环应包含 3 根骨骼, 实际 %d", len(cyc.Bones))
	}
}

func TestMatrixInverseRoundTrip(t *testing.T) {
	m := Mul(Translation(1, 2, 3), [16]float64{
		0, -1, 0, 0,
		1, 0, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	})
	inv, ok := Inverse(m)
	if !ok {
		t.Fatal("可逆矩阵求逆失败")
	}
	if !AlmostEqual(Mul(m, inv), Identity(), 1e-9) {
		t.Error("M * inverse(M) 应等于单位矩阵")
	}
	if _, ok := Inverse([16]float64{}); ok {
		t.Error("奇异矩阵不应可逆")
	}
}

func TestRepairPreservesBindPose(t *testing.T) {
	sk := loadBroken(t)
	index, _ := sk.boneIndex()
	// 记录修复前所有可计算的全局绑定矩阵（重名骨跳过，避免映射覆盖）
	_, dups := sk.boneIndex()
	before := map[string][16]float64{}
	for i := range sk.Bones {
		if _, dup := dups[sk.Bones[i].Name]; dup {
			continue
		}
		if g, ok := sk.GlobalBind(i, index); ok {
			before[sk.Bones[i].Name] = g
		}
	}

	Repair(sk)

	rep := Validate(sk)
	for _, d := range rep.Defects {
		if d.Kind == DefectUnknownWeight {
			t.Errorf("修复后仍有缺陷: %s", d.Message)
		}
	}
	if rep.RootCount != 1 {
		t.Errorf("修复后根数量 = %d, 期望 1", rep.RootCount)
	}

	index2, _ := sk.boneIndex()
	for name, g0 := range before {
		i, ok := index2[name]
		if !ok {
			continue // 被重命名的重复骨跳过
		}
		g1, ok := sk.GlobalBind(i, index2)
		if !ok {
			t.Errorf("修复后 %q 全局矩阵不可计算", name)
			continue
		}
		if !AlmostEqual(g0, g1, 1e-9) {
			t.Errorf("修复改变了 %q 的绑定姿态", name)
		}
	}
}

func TestRepairIdempotent(t *testing.T) {
	sk := loadBroken(t)
	Repair(sk)
	res2 := Repair(sk)
	for _, a := range res2.Actions {
		t.Errorf("二次修复应为空操作, 却执行了: %s", a)
	}
}

func TestHealthySkeletonPasses(t *testing.T) {
	sk := &Skeleton{
		Bones: []Bone{
			{Name: "root", Local: Identity(), InverseBind: Identity()},
			{Name: "child", Parent: "root", Local: Translation(0, 1, 0),
				InverseBind: Translation(0, -1, 0)},
		},
		Vertices: []Vertex{{Weights: []Weight{{Bone: "root", Weight: 1}}}},
	}
	rep := Validate(sk)
	if len(rep.Defects) != 0 {
		t.Fatalf("健康骨架不应有缺陷: %v", rep.Defects)
	}
	if math.Abs(Det(sk.Bones[1].InverseBind)-1) > 1e-9 {
		t.Error("平移矩阵行列式应为 1")
	}
}
