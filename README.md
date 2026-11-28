# Multi-Timeline Field

纯 Go 标准库实现的多时间线碰撞避让实验。四条世界时间线叠在同一张画布上，事件标签、轨道线、焦点游标和图例共享同一套几何约束。

程序不依赖图形 SDK、字体库或图像库；圆角卡片、轨道、菱形锚点、虚线、文字、超采样抗锯齿和 PNG 编码全部在仓库内完成。

## 三帧

### 1. 冲突前

![冲突前](artifacts/01-conflict-before.png)

所有标签保持原始居中位置。红色轮廓表示标签互相重叠，或字面覆盖了游标通道。

### 2. 自动调整

![自动调整](artifacts/02-auto-adjusted.png)

标签按优先级寻找上、下、远侧和左右偏移候选位，同时避开所有轨道线、游标、其它标签和右侧图例。移动后的标签用引线回到原始世界事件锚点。

### 3. 低密度

![低密度](artifacts/03-low-density.png)

更宽的预判窗口会提前淡出并隐藏低优先级标签；所有 17 个世界事件锚点仍然保留。

## 运行

```bash
go run ./cmd/timelineframes
go test ./...
go vet ./...
```

默认输出：

- `artifacts/01-conflict-before.png`
- `artifacts/02-auto-adjusted.png`
- `artifacts/03-low-density.png`
- `artifacts/layout-report.json`

也可以指定输出目录：

```bash
go run ./cmd/timelineframes -out out
```

`go list -m all` 只输出当前模块，没有任何第三方依赖。

## 实现

### 世界事件锚点

场景中的事件只保存世界时间，不保存屏幕像素。每一帧都通过当前视口重新投影：

```text
screenX = X0 + (worldTime - timeStart) / (timeEnd - timeStart) * (X1 - X0)
```

游标绑定到 `Focus` 事件的 `WorldTime`，不缓存上一次的 X 坐标。因此从 `0..80` 缩放到 `38..54` 后，游标、焦点标记和标签引线仍共享同一个投影结果。报告里的 `anchor_checks` 会记录三档缩放下的 `delta_px` 和 `marker_delta_px`，两者都必须为零。

### 碰撞避让

自动帧先把事件按焦点、优先级和时间排序，再为每个标签生成 20 个候选矩形：

- 轨道上方近位与下方近位
- 上方远位与下方远位
- 居中、右偏、左偏、远右偏、远左偏

候选矩形必须完整位于绘图区内，并且不能与以下障碍相交：

- 所有时间线轨道带
- 焦点游标的整条垂直通道
- 已放置标签
- 右侧图例的整块保留矩形

找不到候选位时才隐藏标签；事件锚点和空心菱形仍会渲染。

### 提前显隐

显隐判断使用当前视口下的像素距离，而不是固定时间差。同一轨道上，低优先级事件靠近高优先级事件时：

```text
distance <= hidePx         -> 隐藏
hidePx < distance < fadePx -> 按距离平滑淡出
distance >= fadePx         -> 完全显示
```

自动帧使用 `64 / 132 px` 的预判窗口，低密度帧扩大到 `220 / 280 px`。由于距离由世界时间投影而来，缩放后显隐会自然重新计算。

### 原子图例

图例位于独立保留区，布局器只接收一个整体 `Legend` 矩形，不会移动、换行或拆散其中条目。所有候选标签都必须避开该矩形；视口外事件的标签也会被隐藏，避免在缩放时伸入图例。

### 结果

三帧使用同一批世界事件和同一套投影，只改变标签可见性与候选布局。低密度帧不会删除事件，只减少标签：

- 冲突前：17 个标签，19 个冲突
- 自动调整：14 个可见标签，3 个预判隐藏，0 冲突
- 低密度：8 个可见标签，9 个预判隐藏，0 冲突

## 代码结构

- `internal/timeline/model.go`：世界时间、视口投影、时间线和事件模型
- `internal/timeline/layout.go`：预判显隐、候选位搜索、图例/轨道/游标障碍与冲突统计
- `internal/timeline/canvas.go`：2× 超采样画布、圆角矩形、线、圆、菱形、虚线、文字和降采样
- `internal/timeline/font.go`：内置 5×7 字体
- `internal/timeline/render.go`：三帧的视觉编排、图例、游标和状态信息
- `internal/demo/demo.go`：演示场景与固定画布几何
- `internal/timeline/layout_test.go`：缩放锚点、零冲突、低密度、提前淡出、原子图例和渲染冒烟测试
