# vcolorcheck

纯 Go（仅标准库）实现的顶点色/透明度网格检查与预览工具。读取 ASCII PLY
网格，校验顶点颜色的三类问题，并输出原样、修正后与异常顶点高亮三张预览图。

## 检查项

- **通道范围（range）**：R/G/B 必须落在 `[0,1]`。负值钳到 0、大于 1 钳到 1；
  `NaN` 替换为 0，`±Inf` 分别钳到 0/1。`uchar` 颜色属性先按 `/255` 归一化。
- **Alpha 有效性（alpha）**：显式 alpha 通道必须在 `[0,1]`，`NaN` 视为
  “无可用透明度”并回退为不透明 1.0；缺少 alpha 属性时隐式为 1.0，不算异常。
- **线性/sRGB 声明（colorspace）**：读取 PLY 头 `comment colorspace ...`。
  声明缺失或无法识别时按 DCC 默认假设 sRGB，并标记全部顶点；传入
  `-expect` 且与声明不一致时判定为误标（mislabel），按期望编码解释数据。

修正只会写入被标记的目标顶点：健康顶点在修正前后逐通道完全相同（有单元测试
保证）。透明顶点的最终结果在**线性空间**做 source-over 混合，背景为棋盘格，
混合后的 sRGB 显示色同时写入报告（`blendedRGBA`，`#RRGGBBAA`）。

## 三种预览

| 文件后缀 | 含义 |
| --- | --- |
| `*_raw.png` | 原样预览：复现误标/漏解码导致的整体偏亮（把编码值当线性值直接着色再编码输出），非有限值按 0 落盘 |
| `*_corrected.png` | 修正预览：仅对目标顶点做钳制/替换，按声明（或假设）的色彩空间正确在线性空间光照并编码 |
| `*_highlight.png` | 异常高亮：中性灰网格 + 每类异常的彩色顶点标记 |

高亮图左上角色块图例（无第三方字体依赖）：

- 红色 = 通道范围异常
- 蓝色 = Alpha 异常
- 琥珀色 = 色彩空间声明异常
- 洋红 = 同一顶点命中多类异常

所有图均带灰阶棋盘背景，透明区域可直接看到最终混合结果。

## 使用

```bash
# 生成演示网格（含干净 sRGB / 干净 Linear / 缺声明 / 误标四个 PLY）
go run ./cmd/genmesh testdata

# 检查并渲染（存在异常时进程退出码为 1）
go run ./cmd/vcolorcheck -in testdata/broken_missing.ply -out outputs/missing
go run ./cmd/vcolorcheck -in testdata/broken_mislabel.ply -out outputs/mislabel -expect sRGB
go run ./cmd/vcolorcheck -in testdata/clean_srgb.ply -out outputs/srgb
```

每次运行输出：`*_raw.png`、`*_corrected.png`、`*_highlight.png`、
`*_report.json`（机器可读，含每通道原始值/修正值/原因）和
`*_report.txt`（人类可读摘要）。

## 结构

- `internal/colorspace`：sRGB/线性传输函数与声明解析
- `internal/mesh`：网格类型与 ASCII PLY 解析器（保留越界/非有限值）
- `internal/check`：三类检查、定点修正、透明顶点混合
- `internal/render`：纯 Go 软件光栅器（深度缓冲、Gouraud、棋盘背景、混合）
- `cmd/genmesh`：演示网格生成器
- `cmd/vcolorcheck`：CLI 入口与报告输出

## 测试

```bash
go test -race ./...
```

测试覆盖：异常检测与计数、修正只作用于目标顶点、色彩空间往返与“误标偏亮”
现象、PLY 解析（含 NaN/Inf/uchar）、三种渲染模式与透明混合。
