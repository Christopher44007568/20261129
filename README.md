# VR 双目焦点提示器

纯 Go 标准库实现，不依赖图形 SDK。程序从同一组世界坐标渲染左右眼视图，叠加注意区亮度提升、外围衰减和逐眼偏移校正，并输出舒适度热图。

## 运行

```bash
go run ./cmd/vrfocus
```

默认输出到 `out/`：

- `left.png`：左眼画面
- `right.png`：右眼画面
- `comfort.png`：逐像素舒适度热图
- `report.json`：投影、视差、限幅结果和热图统计

常用参数：

```bash
go run ./cmd/vrfocus \
  -width 640 -height 360 -focal 554 -ipd 0.064 \
  -max-disparity 1.0 -max-vertical-disparity 0.3 \
  -left-x 2.2 -left-y -0.35 -right-x -1.1 -right-y 0.20 \
  -out out
```

运行验证：

```bash
go test ./...
go vet ./...
```

## 实现

### 世界坐标与投影

场景使用米制世界坐标：`X` 向右、`Y` 向上、`Z` 向前。左右眼节点固定在世界坐标 `(±IPD/2, 0, 0)`。任意世界点投影到某只眼：

```text
screenX = width/2  + focal * (worldX - eyeX) / worldZ
screenY = height/2 - focal * (worldY - eyeY) / worldZ
```

场景射线、深度、世界点回读和提示锚点都使用这一投影，不通过移动相机或物体制造“清晰感”。

### 注意区提示

提示场以焦点世界坐标在该眼的投影为锚点，再叠加该眼的校准偏移。角偏心度决定线性光增益：

```text
attention = exp(-0.5 * (eccentricity / attentionRadius)^2)
peripheral = 1 - (1 - floor) * smoothstep(start, end, eccentricity)
gain = peripheral * (1 + boost * attention)
```

因此焦点区域被提亮，外围平滑衰减。角半径而非固定像素半径保证两只眼得到一致的视觉轮廓。所有操作只乘到线性 RGB，不写回深度或世界坐标。

### 逐眼偏移与融合限制

校准偏移以像素为单位分别给左右眼。双眼共模偏移只移动提示位置，不产生额外视差；真正危险的是左右眼偏移差：

```text
residualX = offsetRight.x - offsetLeft.x
residualY = offsetRight.y - offsetLeft.y
```

水平残差被限制在 `±focal * tan(maxDisparity)`，垂直残差被限制在 `±focal * tan(maxVerticalDisparity)`。限幅采用左右对称收缩，保留共模校准中心。报告中的 `cue_residual_disparity_deg` 是相对于世界焦点锚点的附加视差，`cue_within_fusible_range` 必须为 `true`。

世界锚点本身可能要求正常的聚散，但它在两眼中来自同一个世界点；提示只允许在融合域内加入很小残差，避免同一提示落到不同深度而形成重影。

### 舒适度热图

热图遍历左眼每个像素的世界点，将其重新投影到右眼，计算它相对焦点锚点的水平视差。提示区域再叠加校准残差产生的惩罚：

```text
penalty = max(sceneRelativeDisparity / horizontalLimit,
              cueMask * calibrationResidual / limit)
score = 1 - penalty
```

颜色含义：

- 绿色：接近焦点平面，融合舒适
- 黄色：接近配置的融合边界
- 红色：超出融合范围或提示残差过大

热图同样由世界点和固定相机生成；改变提示亮度或校准不会改变热图中的几何视差。

## 代码结构

- `stereo.go`：向量、投影、视差和校准限幅
- `scene.go`：纯世界空间 SDF 场景、射线追踪与着色
- `render.go`：提示场和左右眼渲染
- `heatmap.go`：舒适度评分与伪彩色映射
- `cmd/vrfocus/main.go`：命令行、PNG/JSON 输出
- `*_test.go`：融合限幅、双眼一致性和几何不变量测试
