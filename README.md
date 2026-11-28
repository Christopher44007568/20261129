# 地图分级标签视图

纯 Go 标准库实现的地图标签布局与 SVG 渲染，不依赖图形 SDK、字体光栅器或前端框架。

## 运行

```bash
go run ./cmd/mapview -out out
open out/index.html       # Linux 上也可直接用浏览器打开文件
```

一次生成：

- `out/large.svg`：大图，保留主 / 次 / 末三级标签
- `out/medium.svg`：中图，保留主 / 次两级，移除街巷与 POI
- `out/small.svg`：小图，只保留城市、江河、主干道等主层级标签
- `out/layout.json`：每个视图的可见标签、隐藏原因、碰撞框和完整图例
- `out/index.html`：三档视图的离线索引页

运行验证：

```bash
go test ./...
```

## 关键设计

**分级标签。** `TierPrimary`、`TierSecondary`、`TierTertiary` 是语义层级。缩小视图时裁剪整个层级，而不是把同一批标签的字号一路缩小；主层级在各档视图中保持固定且可读的字号。三档策略定义在 `ViewTier.LabelTierLimit`。

**世界锚点。** 每个标签的 `WorldAnchor` 保存世界坐标；屏幕位置只由 `View.Project` 计算，再加标签自身的固定 `OffsetPixels`。避让过程只读这个结果，绝不改写锚点或偏移量。

**优先级避让。** 可见标签按 `Priority` 降序、层级、稳定 ID 排序后逐个占位。与已占位文本框相交时，低优先级标签记录为 `collision` 并隐藏；高优先级标签的文本框和屏幕锚点不受影响。`outside-view` 与 `tier` 同样作为显式隐藏原因保留在 JSON 中。

**图例不随标签消失。** `Layout.Legend` 从地图的 `Layers` 声明构建。即使某图层所有标签均被层级裁剪或避让隐藏，图例条目仍保留，并报告 `visibleLabels / totalLabels`。

**无图形 SDK。** 文本尺寸由保守的 Unicode 宽度估算器提供，用于碰撞矩形；SVG 文本、路径、标签和图层图例均由标准库字符串输出。调用方也可注入实现 `Measurer` 接口的确定性字体度量。

## 作为库使用

```go
m := mapview.SampleMap()
views := mapview.SampleViews()
result, err := mapview.RenderSet("out", m, views)
if err != nil {
    log.Fatal(err)
}
_ = result
```

单独布局或渲染：

```go
layout, err := mapview.LayoutMap(m, views[2])
svg, err := mapview.RenderSVG(m, layout)
```

视口之外的标签会被隐藏并在 JSON 中标记为 `outside-view`；带标签要素和纯图形要素都使用同一套世界坐标投影。
