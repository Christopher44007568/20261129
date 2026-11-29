# 三维木纹剖切渲染

只用 Go 标准库实现。没有图形 SDK、OpenGL 或第三方图像依赖，PNG 由
`image/png` 编码，光照和体纹理采样均由本仓库内的 CPU 光线求交器完成。

## 输出

运行后生成三张图：

| 文件 | 切面 | 观察到的年轮投影 |
| --- | --- | --- |
| `artifacts/transverse.png` | 端面，`z = 0.24` | 近同心、略偏心的闭合年轮 |
| `artifacts/tangential.png` | 弦切面，`x = 0.52` | 偏轴拱形纹理，与端面窄条连续 |
| `artifacts/oblique.png` | 斜切面，`n·p = 0.20` | 压扁的椭圆、偏心弧线 |

`artifacts/render-manifest.json` 记录种子、尺寸、每张图的切面法线和切面类型。

## 运行

```bash
go run .
```

等价的完整参数：

```bash
go run . -out artifacts -width 1200 -height 900 -samples 2 -seed 20261129
```

`-samples 2` 表示每像素 2×2 超采样。三张图是确定性输出，同一 seed 可复现。

```bash
go test ./...
```

## 三维年轮模型

原木不是一组画在全局 XY 平面上的同心圆，而是一个定义在物体空间的连续密度场：

1. 树心轴线 `C(z)` 随高度缓慢弯曲，年轮中心不是一个固定屏幕坐标。
2. 点 `p=(x,y,z)` 映射到树干局部半径
   `r = sqrt(((x-Cx)/Rx)^2 + ((y-Cy)/Ry)^2)`。
3. 半径叠加了随角度和高度变化的低频扰动，得到不规则、偏心的三维年轮面。
4. `phase = r/ringWidth + ...` 决定年轮相位；晚材阶段密度更高、颜色更深，
   并叠加轴向拉长的纤维噪声和细小孔隙。
5. 每张图仅由光线与切面多边形求交后的世界坐标 `p` 采样该密度场。颜色和
   凹凸光照来自 `density(p)` 的切向梯度，而不是面向相机的二维纹理。

因此切到板材侧面时，同一组年轮面自然形成拱形或条纹投影，而不是同心圆在
边缘突然断开。

## 面与面的连续性

端面和弦切面来自同一个无斜切的板材凸体；斜切样本在此基础上增加一个贯穿
原木的斜切半空间。所有表面都保留 `p` 的世界坐标：

- 共享边线上的两个面使用完全相同的 `SampleAt(p)`；
- 密度场在共享边线上不会因相机或面编号不同而改变；
- `TestSharedSectionEdgesRetainSameField` 分别从相邻面法线方向投射光线，
  验证落点与 `Density/Phase/Radial` 一致。

代码结构：

- `internal/wood/field.go`：树心、三维半径、早晚材与纤维密度。
- `internal/wood/geometry.go`：凸木块、半空间和光线求交。
- `internal/wood/material.go`：密度配色、切向梯度凹凸和棚拍光照。
- `internal/wood/render.go`：相机、三视图和并行超采样。
- `main.go`：CLI、PNG 与 manifest 输出。
