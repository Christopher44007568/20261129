# 材质槽 / 实例 / 绘制记录映射校验

渲染批次重排后若没有同步重建材质索引，材质 ID 会与零件错位，局部改色就会刷到
相邻零件。本项目用 Go 标准库复现该问题并给出校验工具：建立材质槽、实例 ID 与
绘制记录三者映射，渲染正确结果、错误映射结果和差异热图，并通过“改一个槽位”
探针验证修改是否只影响目标实例。

## 场景

- 5 个相邻零件实例，每个实例由 2 条绘制记录组成。
- 8 个材质槽：槽 0-4 已分配给实例 0-4，槽 5-7 从未使用。
- 批次按错误顺序提交槽位（整体错位一格）：实例 1-4 的记录绑定了左侧相邻
  零件的槽位；槽 4 因此成为没有任何记录引用的孤立槽。

## 输出（默认写入 `output/`）

- `01_correct_mapping.png`：按实例预期槽位渲染的正确结果。
- `02_buggy_mapping.png`：按批次实际提交槽位渲染的错误结果。
- `03_difference_heatmap.png`：逐像素颜色距离热图（绿→黄→红），附 0-100% 图例。
- `04_edit_correct_mapping.png` / `05_edit_buggy_mapping.png`：修改槽 2 颜色后，
  分别在正确/错误映射下的渲染结果。
- `report.md`：检查表，包含全部材质槽（含孤立槽与未使用槽）、绘制记录映射、
  实例热区统计和两次改色探针结果。
- `summary.json`：与报告等价的机器可读结果。

## 校验结论

- 正确映射下，改槽 2 只重绘实例 2，`isolated = true`，无任何相邻实例变化。
- 错误映射下，槽 2 被实例 3 的记录绑定，改色泄漏到实例 3，
  `isolated = false`、`bleed = [3]`。
- 检查表逐行列出 8 个槽位，状态为 `healthy` / `misbound` / `orphan` / `unused`，
  未使用材质同样出现在表中。

## 运行

```sh
go run . output
go test ./...
```

仅依赖 Go 标准库，无需安装任何额外组件。

## 代码结构

- `internal/engine/types.go`、`scene.go`：材质槽、实例、绘制记录数据模型与演示场景。
- `internal/engine/mapping.go`：三方映射构建与槽位/记录分类。
- `internal/engine/render.go`、`heatmap.go`、`font5x7.go`：帧渲染、热图与内置位图字体。
- `internal/engine/edit.go`：槽位改色副本与逐实例差异探针。
- `internal/report/`：Markdown 检查表与 JSON 汇总。
