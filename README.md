# Color-safe route system

一个零外部依赖的 Go 可视化程序。它把原来的“红绿只靠色相区分”改成了四重编码：

- 亮度阶梯：四条线路的灰阶亮度严格拉开。
- 线宽阶梯：线路越亮，线宽越粗。
- 符号阶梯：圆、三角、方块、菱形分别对应四条线路。
- 线型阶梯：实线、长虚线、点线、点划线。

程序使用 Machado (2009) 色盲矩阵在线性 sRGB 中模拟红色盲、绿色盲和蓝色盲，并在模拟后把相对亮度恢复到原色，因此灰阶视图不会把线路合并成同一条灰带。

## 运行

```bash
go run ./cmd/routepalette -space oklch
go run ./cmd/routepalette -space cielch
```

输出默认写入：

- `artifacts/route-safety-oklch.png`
- `artifacts/route-safety-cielch.png`

也可以指定路径：

```bash
go run ./cmd/routepalette -space cielch -out out/routes.png
```

色板空间可切换为 `oklch` 或 `cielch`。两者都会经过 sRGB 边界内的色度收缩，并共享同一套亮度、线宽、符号和线型编码；只改变感知色彩空间中的色相与彩度表达。

## 输出内容

生成的 2000×1440 PNG 包含：

- Normal vision
- Protanopia
- Deuteranopia
- Tritanopia
- Grayscale
- Encoding audit（最小 L* 差、灰阶对比度和各模拟下的最小 Lab 距离）

正常视觉与三种色盲视图构成四联视觉对照，灰阶面板用于确认亮度冗余仍然成立。底部图例同时展示亮度阶梯、线宽与符号键，以及色彩空间切换方式。

## 验证

```bash
go test ./...
go list -m all
```

测试覆盖 OKLCh/CIELCh 往返转换、CVD 前后亮度保持、灰阶不合并、线宽与符号唯一性，以及 PNG 渲染。`go list -m all` 只应输出当前模块，不包含任何第三方依赖。

所有绘制均使用 Go 标准库：色彩转换、PNG 编码、抗锯齿线/多边形、内置 5×7 字体和排版都在仓库内实现。
