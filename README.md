# 20261129

Repository initialized for 20261129.

## LOD 迟滞选级演示

纯 Go 标准库实现，无外部依赖：

- `lod.go` — 屏幕空间误差（SSE）计算、朴素选级、迟滞选级器
- `sim.go` — 物体在阈值附近往复抖动的路径模拟，末段回到原位
- `chart.go` / `report.go` — SVG 抖动路径图、LOD 事件表、连续帧预览色块缩略图
- `main.go` — 串联模拟并生成 `report.html`

```sh
go run .    # 生成 report.html
go test .   # 验证：同尺寸不切换、死区吸抖、归位稳定、迟滞减少切换
```
