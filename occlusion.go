package main

import "math"

// sampleHeight 对高度场做双线性采样，越界返回 -1（远处视为低洼地，
// 不会反过来遮挡画面内部）。
func sampleHeight(height []float32, w, h int, fx, fy float32) float32 {
	if fx < 0 || fy < 0 || fx > float32(w-1) || fy > float32(h-1) {
		return -1
	}
	x0 := int(math.Floor(float64(fx)))
	y0 := int(math.Floor(float64(fy)))
	x1 := clampi(x0+1, 0, w-1)
	y1 := clampi(y0+1, 0, h-1)
	tx := fx - float32(x0)
	ty := fy - float32(y0)
	v00 := height[y0*w+x0]
	v10 := height[y0*w+x1]
	v01 := height[y1*w+x0]
	v11 := height[y1*w+x1]
	top := v00*(1-tx) + v10*tx
	bot := v01*(1-tx) + v11*tx
	return top*(1-ty) + bot*ty
}

// DirectionalOcclusion 返回每个像素在给定方向光下的可见性，范围 [0,1]：
// 1 表示完全受光，0 表示完全处于阴影中。
//
// 算法为高度场上的地平线光线步进（horizon ray march）：从像素出发沿
// 光源水平投影方向走，若沿途某处高度高于光线本身，则该像素被遮挡。
// 因为遍历方向由光源决定，左右灯会在物体对侧分别投下阴影。
//
// elevation 是光源仰角（弧度），值越低阴影越长；softness 给阴影边缘
// 加上半影过渡。
func DirectionalOcclusion(height []float32, w, h int, dir Vec3, elevation, softness float32) []float32 {
	// dir 指向光源，遮挡物位于像素背光的一侧，因此沿 -dir 步进。
	inv := 1.0 / float32(math.Hypot(float64(dir.X), float64(dir.Y))+1e-8)
	dx, dy := -dir.X*inv, -dir.Y*inv
	sunSlope := float32(math.Tan(float64(elevation))) // 光线高度/水平距离

	maxDist := float32(math.Hypot(float64(w), float64(h)))
	occ := make([]float32, w*h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := y*w + x
			base := height[p]
			fx, fy := float32(x), float32(y)
			visibility := float32(1)

			for step := float32(1.5); step < maxDist; step += 1.5 {
				sx := fx + dx*step
				sy := fy + dy*step
				if sx < 0 || sy < 0 || sx > float32(w-1) || sy > float32(h-1) {
					break
				}
				rayHeight := base + sunSlope*step
				blocker := sampleHeight(height, w, h, sx, sy)
				if blocker > rayHeight {
					// 平滑过渡产生半影，避免硬边锯齿。
					penumbra := clampf((blocker-rayHeight)/(softness+1e-6), 0, 1)
					if penumbra < visibility {
						visibility = penumbra
					}
					if visibility <= 0.01 {
						visibility = 0
						break
					}
				}
			}
			occ[p] = visibility
		}
	}
	return occ
}
