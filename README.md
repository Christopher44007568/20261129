# 20261129

Repository initialized for 20261129.

## depthcoding

纯 Go 标准库实现（零外部依赖）的深度冗余编码对照渲染。

四种深度编码（近 → 远）：

- 色相：暖红 → 冷蓝
- 亮度：亮 → 暗
- 轮廓：粗 → 细
- 尺寸：大 → 小

运行：

```sh
go run .        # 生成三张对照图到 artifacts/
go test ./...   # 校验编码单调性与无颜色模式的灰度纯净性
```

输出：

- `artifacts/full.png` — 四种编码全开
- `artifacts/color_only.png` — 仅色相 + 亮度（低亮度屏幕上远处暗物体易丢失）
- `artifacts/no_color.png` — 关闭颜色，仅靠轮廓 + 尺寸仍可分辨前后关系
