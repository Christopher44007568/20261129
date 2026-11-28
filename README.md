# 地图跨显示器色域映射模拟（纯 Go，仅标准库）

同一张地图分别投到 **Rec.2020 宽色域 / 600 nit** 与 **普通 sRGB / 100 nit** 两台显示器，
演示色域压缩、亮度重映射和关键色约束。不依赖任何图形 SDK，PNG 输出仅用标准库
`image`/`image/png`，颜色数学全部手写。

## 运行

```bash
go run ./cmd/sim out
```

产物：

- `out/monitor_wide_rec2020.png`：宽色域显示器模拟图
- `out/monitor_srgb.png`：普通 sRGB 显示器模拟图
- `out/comparison.png`：左右并排对比图

测试：

```bash
go test ./...
```

## 数据与坐标系

- 场景在 `internal/scene` 中以**设备无关**方式描述，颜色存为线性 Rec.2020 绝对亮度
  （cd/m²，nit），SDR 参考白为 100 nit。
- 地图含纸底色、水域、公园、城区、次级道路、HDR 高光（300/600 nit）、两个超出 sRGB
  色域的霓虹色区，以及受保护的蓝色路线与琥珀色警示菱形。
- 2x 超采样缓冲，输出时按 2×2 块在编码空间平均，得到抗锯齿边缘。

## 渲染管线（`internal/render/pipeline.go`）

对每个非关键像素（Rec.2020 nit → 面板 8-bit 编码）：

1. **归一化**：除以 100 nit，使 1.0 = SDR 参考白。
2. **亮度重映射**（`colorfx.ToneCurve`）：SDR 漫反射区线性缩放到该面板白电平；
   白以上用有理肩部曲线把 HDR 高光压缩到面板峰值，输出严格落在 `[0,1]`，单调且不裁剪。
   宽屏白电平 0.67、肩部平缓以保留更多高光层次；sRGB 白电平 1.0、无 HDR 余量。
3. **色域转换**：sRGB 面板经 XYZ 从 Rec.2020 转到 sRGB 基色。
4. **背景降饱和**：仅 sRGB 面板在 OKLCh 圆柱空间把背景色度乘 0.7（明度、色相不变）。
5. **色域压缩**（`colorfx.CompressToGamut`）：对越界色在 OKLab 中固定 L、h，用二分
   缩减色度 C 直到进入目标色域，保持色相、避免硬裁剪。

## 关键色约束

路线（蓝）与警示（琥珀）定义为 sRGB 编码常量（`scene/palette.go`），在 `processKey`
中**绕过**色调与色域处理，直接以相同 8-bit 值写入两台显示器，因此逐字节一致、绝不换色。
两色的 OKLab 色差有测试下限（dE ≥ 25），保证警示与路线始终可区分；二者本身位于 sRGB
色域内，天然不超过任一显示范围。

## 包结构

- `internal/colorfx`：sRGB 传递函数、RGB↔XYZ（sRGB/Rec.2020）、OKLab/OKLCh、
  色域压缩、降饱和、亮度重映射。
- `internal/scene`：图层语义、广色域调色板、过程化地图与基础光栅化。
- `internal/render`：显示管线、超采样降频、5×7 点阵字、图例与标题。
- `cmd/sim`：生成三张 PNG。
