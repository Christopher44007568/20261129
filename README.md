# 材质节点图诊断与预览

纯 Go 标准库实现，不依赖图形 SDK、字体文件或第三方包。程序分析材质节点图，
并把节点图、错误材质球、正确材质球和死节点裁剪证明渲染到一张诊断看板。

![诊断看板](artifacts/material_diagnostics.png)

```bash
go run .
go test -count=1 ./...
go vet ./...
```

默认输出到 `artifacts/`：

- `material_diagnostics.png`：完整诊断看板。
- `preview_valid.png`：正确子图求值出的釉面陶土材质球。
- `preview_error_cycle.png`：循环阻断时的红色诊断材质球。
- `preview_error_type.png`：类型冲突阻断时的琥珀色诊断材质球。
- `prune_before.png` / `prune_after.png`：删除死节点前后的有效材质图，逐像素一致。
- `report.json`：节点、循环、类型错误、死节点、预览覆盖率和裁剪哈希审计。

## 检查规则

### 节点拓扑

`tarjan()` 对整张图求强连通分量（SCC）。只要 SCC 含多个节点或存在自环，
该分量内**每一个节点**都会得到 `CYCLE` 状态和红色边框；诊断路径由闭合的
SCC 路径生成。示例闭环是：

```text
mathAdd -> mathPow -> clampB -> mathAdd
```

闭合边另带警示标记，避免只高亮入口节点而漏掉链中成员。

### 输入输出类型

端口类型为 `FLOAT`、`COLOR`、`VECTOR`、`MATERIAL`，不做隐式转换。每条实际
进入材质输出的连线都要求源端口类型与目标端口类型严格相等；必需输入未连接
也会报错。示例故意把 `rampC.Color (COLOR)` 接到
`principledC.Roughness (FLOAT)`，因此输出 C 被阻断。

错误只阻断其实际可达的材质输出。死节点里的错误不会被误报为有效材质的阻断
错误。

### 死节点

从所有材质输出节点反向遍历入边，得到可达集合；集合之外的节点即死节点。
示例死节点为 `rampD`、`voronoiD`、`valueD`。`PruneDead` 返回新图，不修改原图；
删除后再次分析必须为零死节点，且有效输出仍保持有效。

## 预览策略

- 有效输出会编译为按拓扑序求值的 `MaterialProgram`，材质球逐像素执行节点图，
  因此 Noise / Ramp / Roughness 等结果真实参与着色。
- 循环、类型冲突、缺失输入或拓扑损坏的输出改用高对比诊断着色器：斜纹球面、
  虚线故障环、中央警示符号和对应错误色。预览窗口不会退化为空白。
- 错误色：循环为红色，类型冲突为琥珀色，缺失/损坏为紫色。
- 删除死节点前后，对有效材质球做原始 RGBA 像素 SHA-256 与逐像素比较，二者
  完全相同才判定裁剪安全。

## 演示图

| 区域 | 内容 | 结果 |
| --- | --- | --- |
| A | UV -> Noise -> Ramp -> Principled -> Output | 有效，釉面陶土 |
| B | 三个 Math 节点组成闭环 | 循环，3/3 节点标记 |
| C | Color 输出接到 Float 输入 | 类型冲突，输出阻断 |
| D | 无路径到任何输出 | 3 个死节点，可安全裁剪 |

看板顶部汇总 `3` 个输出、`2` 个阻断、`1` 个有效、`0` 个空白预览；底部账本
分别列出 SCC、端口错误和不可达节点，并展示裁剪前后相同哈希与 `0 PIXEL DELTA`。

## 主要文件

- `analysis.go`、`analyze.go`：Tarjan SCC、端口类型检查、反向可达与输出报告。
- `material.go`、`procedural.go`：材质图编译、逐像素求值和程序化纹理。
- `sphere.go`、`canvas.go`、`font.go`：软件材质球、2× 超采样画布与内置位图字体。
- `graphview.go`、`preview.go`、`ledger.go`、`dashboard.go`：节点图、预览窗口、
  诊断账本与看板合成。
- `imageio.go`、`report.go`、`main.go`：PNG/JSON 产物、哈希与命令入口。
- `materialgraph_test.go`：回归测试。

## 验证覆盖

- SCC 内所有节点均标记为循环，下游 Ramp 不误标。
- 循环路径闭合且覆盖 SCC 全部节点。
- `COLOR -> FLOAT` 被识别为阻断型端口错误，两端节点均标记。
- 必需输入缺失会使输出进入 `diagnostic-missing`。
- 循环和类型错误材质球均包含足量非背景像素、独立色阶与诊断色。
- 有效材质在 13×13 UV 采样点上的签名裁剪前后完全一致。
- 裁剪前后有效材质球逐像素差异为 `0`，SHA-256 相同，原图未被修改。

`go test` 与 `go vet` 均通过；`go list -m all` 只输出当前模块。
