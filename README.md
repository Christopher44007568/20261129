# Layered HUD

纯 Go 标准库实现的分层战术 HUD。程序不引入图形 SDK、系统字体或第三方依赖，直接生成 PNG。

```sh
go run .
go test ./...
```

默认输出到 `artifacts/`：

- `hud_color.png`、`hud_grayscale.png`、`hud_reduced.png`：960×600 的四层合成界面。
- `frames/{color,grayscale,reduced}_frame_00.png` 到 `_07.png`：8 帧动效。
- `frames/*_contact_sheet.png`：4×2 动效确认表。
- `frames/layer_*_{color,grayscale,reduced}.png`：透明背景的单层审查图。
- `frames/layer_contact_sheet_color.png`：四层分别合成后的 2×2 总览。
- `hud_metrics.json`：层级参数、准星禁入区和关键对比度审计。

## 视觉层级

信息层级不只依赖颜色深浅，尺寸、透明度、轮廓和动效同时编码优先级。

| 层 | 内容 | 字号 | 不透明度 | 文字轮廓 | 动效 |
| --- | --- | ---: | ---: | ---: | --- |
| Warning | MISSILE LOCK / EVASIVE ACTION | 3× | 1.00 | 2 px | 4 级：快速抖动、边缘脉冲 |
| Objective | OBJECTIVE / REACH LZ ECHO | 2× | 0.94 | 1 px | 3 级：目标标记上下浮动、环形呼吸 |
| Auxiliary | 状态、燃料、信号、高度 | 1× | 0.64 | 0 px | 1 级：低对比度扫描线 |
| Crosshair | 武器准星 | 固定尺寸 | 1.00 | 1 px 暗色保护 | 0 级：位置完全静止 |

准星周围有半径 68 px 的禁入区。警告、目标和辅助层都位于该区域之外，测试会逐像素检查，避免次要提示遮挡准星。

## 低饱和模式

`grayscale` 只保留亮度，`reduced` 把彩度压到 16%。两者都在最终合成后做亮度保持转换，因此关键警告、目标文字和准星不会因为去色而消失；原有尺寸、轮廓和动效层级继续生效。

## 实现

- `canvas.go`：直通 alpha 画布、SDF 圆角矩形、抗锯齿圆/线/多边形。
- `font.go`：内置 5×7 像素字体与描边排版。
- `hud_layers.go`：四个操作层的布局和动效。
- `scene.go`：背景、帧时钟与合成顺序。
- `export.go`：PNG、4×2 动效表、单层图和 JSON 审计报告。
- `hud_test.go`：层级单调性、亮度保持、关键文字对比度和准星禁入区测试。

运行 `go list -m all` 只会输出当前模块。
