# 分层深度图像重投影

零外部依赖的 Go 实现。程序化生成一幅多层 LDI（分层深度图像），在头部视角位移后重新投影，输出原视图、目标视图和带来源层的补洞掩码。

## 运行

```bash
go run ./cmd/ldi-reproject -out out
```

默认参数会生成并写入：

- `out/original.png`：源视角合成结果。
- `out/target.png`：相机位移、yaw/pitch 改变后的目标视图。
- `out/holes.png`：补洞掩码。
- `out/report.json`：相机参数、逐层补洞数量、回退数量和耗时。

常用参数：

```bash
go run ./cmd/ldi-reproject \
  -width 640 -height 480 \
  -yaw 4.5 -pitch -0.8 \
  -dx 11 -dy -1 -dz 0 \
  -splat 1 -fill-radius 40 \
  -out out
```

`-no-fill` 可关闭封闭空洞的最近邻回退。将 `-dx`、`-yaw` 调大可以看到更宽的视差空洞。

## 实现

1. `BuildDemoLDI` 从头部、鼻部、颈部和肩部的椭球体与两个背景平面反向投射，每个源像素保存从近到远的颜色/深度层。前景之后的平面样本构成隐藏背景层。
2. `WarpLDI` 将每一层反投影到世界坐标，再投射到目标相机。每个投影样本做自适应像素泼溅，目标像素以相机空间 Z 值进行 Z-buffer 竞争。
3. 深度更小的前景始终获胜，因此后景不会穿过前景。只有近层未覆盖的目标像素才会由更深的隐藏层显示。
4. 目标像素最终来源层索引大于 0 时，说明它是由 LDI 隐藏层恢复的视差空洞。
5. 对仍为空、且不与目标画布外部连通的封闭小洞，执行有最大半径限制的最近邻回退。回退像素继承捐赠像素的颜色、深度和来源层。
6. 由源图最外圈样本产生的投影边缘不计为遮挡空洞，避免把视锥边缘误报成补洞区域。

## 掩码与来源层

`holes.png` 为不透明底图：

- 深色：无补洞，或普通 layer 0 像素。
- 彩色：真实视差空洞，颜色表示来源层。
- 同色变暗：最近邻回退填充，颜色仍表示捐赠像素的来源层。
- 红色：未能填充的封闭空洞。

固定配色：

| 来源层 | 颜色 |
| --- | --- |
| 0 | `#4aa2ff` |
| 1 | `#34e18b` |
| 2 | `#ffb040` |
| 3 | `#e163f2` |
| 4 | `#3ddcdb` |

更多层使用黄金角 HSV 色相扩展。`report.json` 的 `hole_layer_counts` 给出最终掩码中各来源层的像素数，`fallback_layer_counts` 给出最近邻回退的来源层分布。

核心 API：

- `Layer{Color, Depth, SourceLayer}`：一个源像素上的层样本。
- `LDI.Width/Height/Pixels`：每像素按深度从近到远排序的层栈。
- `WarpLDI(source, sourceCamera, targetCamera, config)`：重投影并返回目标像素、掩码和统计。
- `HolePixel{Class, SourceLayer, SourceX, SourceY}`：逐像素标记隐藏层补洞、回退、未解决或非空洞，并保留来源。

## 验证

```bash
go test ./...
go vet ./...
```

测试覆盖相机正反投影、层序、前景遮挡、隐藏层视差补洞、来源层传播、封闭空洞回退和画布外区域不填充。
