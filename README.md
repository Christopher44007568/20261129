# 20261129

Repository initialized for 20261129.

## thumbgrid — 资产缩略图网格工具

纯 Go 标准库实现，无需安装任何额外组件。统一相机、灯光与背景渲染
资产缩略图网格，叠加资产状态颜色、错误图标与尺度参照条；缺材质资产
用品红/灰色棋盘格渲染，绝不使用纯黑占位。

```sh
go build -o thumbgrid .
./thumbgrid -out thumbnails.png -cell 220 -cols 4
go test ./...
```

- `render.go` / `raster.go` — 统一相机（固定视角与焦距）、三点光照、
  工作室渐变背景，z-buffer 软光栅化，资产归一化到单位球。
- `validate.go` — 法线（零长/翻转/非单位）、UV（缺失/越界/退化）、
  材质缺失、尺度合理性检查。
- `overlay.go` — 状态色边框与标题条（绿/黄/红）、错误图标徽章
  （NRM/UV/MAT/SCALE）、带刻度的米制尺度参照条。
- `font.go` — 内置 5x7 位图字体，无外部字体依赖。
