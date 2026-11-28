# skincheck

蒙皮模型权重检查 / 自动修正 / 软件渲染工具。纯 Go 标准库，无第三方依赖。

导入的蒙皮模型若顶点权重和不为 1，动画时会被拉出"长针"。本工具提供：

- **权重和检查**：逐顶点报告权重和 ≠ 1（容差 1e-4）
- **零权重骨检查**：报告并清理权重为 0 的影响项
- **索引范围检查**：报告越界骨骼索引（含负索引）
- **超四骨检查**：逐顶点指出超过 4 个骨骼影响的顶点
- **自动修正**：丢弃越界/零权重项、合并重复骨骼、保留最强 4 个影响、
  归一化权重和为 1；修正后绑定姿态不变（自动验证 drift ≈ 0）
- **软件渲染**：静态绑定姿态、极端姿态、缺陷顶点红点高亮，输出 PNG

## 用法

```sh
go build -o skincheck .

./skincheck gen model.json                       # 生成带缺陷的样例模型
./skincheck check model.json                     # 输出逐顶点缺陷报告
./skincheck fix model.json fixed.json            # 自动修正并验证绑定姿态
./skincheck render model.json out.png            # 渲染绑定姿态
./skincheck render model.json out.png extreme --highlight
                                                 # 极端姿态 + 缺陷高亮
./skincheck demo out                             # 一键跑完整流程
```

`demo` 生成：缺陷模型 JSON、修正后 JSON、静态渲染、修复前极端姿态
（可见长针）、缺陷高亮图、修复后极端姿态（长针消失）。

## 模型格式

JSON：`bones`（名称/父索引/绑定平移+轴角旋转）、`vertices`（位置 +
`influences` 骨骼权重对）、`faces`（三角形索引）、`poses`（命名姿态，
每骨骼轴角旋转）。蒙皮采用线性混合（LBS）：`p' = Σ wᵢ·Gᵢ·Bᵢ⁻¹·p`。

## 测试

```sh
go test ./...
```
