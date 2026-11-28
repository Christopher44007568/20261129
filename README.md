# 工业设备多角度 Impostor

纯 Go、仅标准库实现的软件渲染演示。程序化生成一台泵组设备，近景走完整三角形光栅化，远景使用多角度 G-buffer impostor；页面可实时切换方位/俯仰，并同时给出近景实体、远景代理和差分热图。

## 运行

```bash
go run ./cmd/impostor
```

打开 `http://127.0.0.1:8080`。启动时会生成 `out/` 下的静态产物，然后启动 HTTP 服务。

只生成图片和动画、不启动服务：

```bash
go run ./cmd/impostor -generate-only -out out
```

常用参数：

```bash
go run ./cmd/impostor -addr 127.0.0.1:9000 -width 640 -height 480 -yaw-count 24
```

运行测试：

```bash
go test ./...
```

## 产物

- `out/near.png`：目标视角的近景实体渲染。
- `out/far.png`：目标视角的远景 impostor。
- `out/diff.png`：颜色误差与覆盖率误差的差分热图。
- `out/comparison.png`：近景、代理、差分三联图。
- `out/atlas.png`：24 个方位角的多角度图集。
- `out/normals.png`：八面体压缩法线可视化。
- `out/view-switch.gif`：两个观测角之间的连续切换动画。
- `out/manifest.json`：角度、分辨率、法线字节数和差分统计。

## 实现

### 近景实体

`scene.go` 用箱体、圆柱、球、圆环和法兰螺栓组合出泵体、电机、联轴器护罩、管路、阀门手轮与控制柜。`raster.go` 在 2× 超采样缓冲上做近平面裁剪、透视校正插值和 z-buffer 光栅化，再下采样为带局部覆盖率的 G-buffer。`shading.go` 使用方向光、填充光、Schlick Fresnel 和粗糙度驱动的 Blinn 高光。

### 多角度 Impostor

默认捕获 24 个方位角 × 5 个俯仰角，共 120 帧。每帧保存：

- sRGB 反照率：3 字节/像素。
- 八面体法线：2 字节/像素。
- 材质：1 字节，打包粗糙度、高光强度和金属度。
- 覆盖率：1 字节。
- 深度：2 字节。

法线先映射到八面体平面再量化为两个字节，测试中的最大往返角度误差小于 1.2°。运行时解码法线，并根据当前目标相机和灯光重新计算高光，因此代理不会把高光“烘焙死”。

### 视角切换与单轮廓

不直接对两张角度图做 alpha 交叉淡化。运行时把四个邻近角度样本按各自捕获相机做深度重投影：

1. 从样本像素深度重建世界点，再投到目标相机。
2. 使用 2×2 双线性泼溅和深度缓冲合成，先对齐几何。
3. 仅用角权重最高的主视角着色，避免多套法线/颜色叠加产生内部重影。
4. 把每帧覆盖率转为有符号距离场（SDF），按角权重融合后重建 alpha。

SDF 融合只生成一条轮廓脊线，不会出现两张轮廓叠加；边缘像素仍输出 `0 < alpha < 255` 的覆盖率，而不是硬切。自动测试会检查 22.5° 中间视角的轮廓连通分量和中线穿越次数都为 1，并确认存在部分透明边缘像素。

### 差分图

近景与代理在同一相机、同一灯光下渲染。差分图叠加颜色差异和覆盖率差异，`manifest.json` 同时记录 PSNR、平均颜色误差与覆盖率不匹配率。

## HTTP 接口

- `GET /frame/near?yaw=34&pitch=6`
- `GET /frame/far?yaw=34&pitch=6`
- `GET /frame/diff?yaw=34&pitch=6`
- `GET /api/stats?yaw=34&pitch=6`
- `GET /files/atlas.png`
- `GET /files/normals.png`
- `GET /files/view-switch.gif`

前端只用浏览器原生 HTML/CSS/JS 控制视角参数和图片地址；所有光栅化、重投影、法线解码、覆盖率和差分计算都在 Go 中完成，没有第三方依赖。
