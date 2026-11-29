# GGX Environment Specular Prefilter

零外部依赖的 Go 程序：把 512x256 HDR equirectangular 环境贴图预滤波成
10 级镜面 mip。滤波保留窄方向峰与总能量，而不是逐级盒式模糊。

## 运行

```bash
go test ./...
go run .
```

输出写入 `artifacts/`：

- `environment.png`：程序化 HDR 环境贴图。
- `mip_chain.png`：10 级 mip，带级别、尺寸、粗糙度和 alpha。
- `specular_sphere.png`：粗糙度 0 的镜面球，直接采样 mip 0。
- `rough_metal.png`：粗糙度 0.38 的铜金属球，经三线性 mip 采样。
- `error_map.png`：产线预滤波与全分辨率立体角求积参考的误差图。
- `validation.json` / `validation.txt`：数值校验报告。

## 算法

- 粗糙度映射：第 `l` 级 `r(l)=l/(mips-1)`，GGX 参数 `alpha=r^2`；
  零粗糙度使用 `1e-5` 作为数值下限。
- 低粗糙度：围绕表面法线做 GGX 半向量重要性采样，反射得到入射方向；
  mip 1 的峰均比仍大于 160，避免窄高光被平均掉。
- 中高粗糙度：从按立体角加权的源贴图金字塔做确定性 GGX 求积，
  每个源纹素权重为 `D_GGX * NdotL * dOmega`，消除随机散斑。
- 能量：每级按精确纹素立体角计算亮度均值，并归一化到源图均值；
  1x1 最大 mip 直接写入源图均值，平均误差为零。
- 渲染：反射向量按粗糙度选择 mip 并做级间插值，ACES 色调映射，
  9x 超采样；镜面球展示尖锐方向峰，粗糙金属展示预滤波后的宽高光。

## 校验摘要

- 最大 mip 平均亮度误差：`0.00000000%`
- mip 1 峰均比：`161.334`
- 全源求积参考相对 L2：`0.002226`
- 参考误差均值 / P99 / 最大：`0.065% / 0.324% / 0.930%`

所有图像只用 Go 标准库 `image`、`image/color`、`image/png` 生成。
