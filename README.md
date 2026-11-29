# 双约束交叉排线

纯 Go 标准库实现的软件渲染器，用世界空间相位和屏幕空间导数共同约束交叉排线。
排线不是固定屏幕贴图：相机移动时，线条跟着物体表面移动；缩放时，屏幕导数负责
带限和抗锯齿，世界尺度负责线距本身。

## 为什么缩放不会突然变黑

每个表面先给出世界尺度的排线梯度 `U`、`V`：

```text
u(p) = dot(p, U) + u0
v(p) = dot(p, V) + v0
q    = (u*cos(a) + v*sin(a)) / worldPeriod
```

`q` 的相位只由世界坐标决定。相机射线通过命中点切平面投影后得到每像素表面足迹
`dp/dx`、`dp/dy`，于是：

```text
qx = dot(dp/dx, grad q)
qy = dot(dp/dy, grad q)
f  = hypot(qx, qy)          // 每像素的周期数
Ppx = 1 / f                 // 每周期占多少像素
```

线中心距离为 `d`（周期单位），屏幕线宽和像素距离由 `f` 转换。频率过高时，
清晰线覆盖率会平滑过渡到该线族的面积平均占空比：

```text
duty  = lineWidth / worldPeriod
lod   = smoothstep(1.7, 3.7, Ppx)
alpha = mix(duty, crispLineCoverage, lod)
```

这一步是问题的关键：`Ppx < 1` 时不会让一个共享像素变成 100% 墨色，而是收敛到
有限的 `duty`。多层交叉线再用 `1-(1-a)(1-b)(1-c)` 合成，并受 `MaxInk` 上限约束。
缩放、近景和掠射轮廓都不会再出现整片突然变黑。

## 场景

- `sphere`：解析球体，平面世界坐标线场，验证轮廓处的导数压缩。
- `cloth`：正弦叠加高度场，布料折叠改变投影足迹和线条疏密。
- `plate`：带圆角和轻微起伏的旋转薄板，`U/V` 基向量随板体旋转，排线锁定在物体上。

渲染使用解析/近似 SDF 光线步进、中心差分法线、切线平面射线微分，以及 3x3
超采样。所有图像、字体和标签均由标准库生成，没有第三方依赖。

## 输出

```text
artifacts/sphere.png   球体放大图
artifacts/cloth.png    布褶放大图
artifacts/plate.png    旋转板放大图
artifacts/gallery.png  三图总览
artifacts/motion.png   四个平移视角的连续性对照
```

## 运行

```bash
go test ./...
go run ./cmd/hatchdemo
```

默认输出为每张 `1100x880`、3x3 超采样。可覆盖参数：

```bash
go run ./cmd/hatchdemo -width 1400 -height 1120 -samples 3 -out artifacts
go run ./cmd/hatchdemo -only plate -width 900 -height 720 -samples 2
```

## 测试覆盖

`hatch_test.go` 检查世界相位稳定、极端表面足迹不饱和、LOD 过渡连续、暗部增加
交叉线族。核心实现位于 `hatch.go`、`camera.go` 和 `render.go`。
