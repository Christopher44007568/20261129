package main

import "math"

// Vec3 是右手坐标系下的三维向量：x 向右、y 向下、z 朝向观察者。
type Vec3 struct {
	X, Y, Z float32
}

func (v Vec3) dot(o Vec3) float32 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) normalized() Vec3 {
	l := float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
	if l < 1e-8 {
		return Vec3{0, 0, 1}
	}
	return Vec3{v.X / l, v.Y / l, v.Z / l}
}

// boxBlur 是可分离的 3x3 均值滤波，边界采用钳制采样。
func boxBlur(src []float32, w, h int) []float32 {
	tmp := make([]float32, w*h)
	out := make([]float32, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := y*w + x
			tmp[p] = (src[y*w+clampi(x-1, 0, w-1)] +
				src[p] +
				src[y*w+clampi(x+1, 0, w-1)]) / 3
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := y*w + x
			out[p] = (tmp[clampi(y-1, 0, h-1)*w+x] +
				tmp[p] +
				tmp[clampi(y+1, 0, h-1)*w+x]) / 3
		}
	}
	return out
}

// HeightField 从明暗场重建一个平滑的相对高度场。
// 多次盒式模糊消除纹理细节，只保留大尺度的隆起/凹陷结构，
// 归一化到 [0,1] 后再乘以 zScale，把高度换算到与像素距离同量纲，
// 这样方向遮挡中的仰角斜率才有物理意义。
func HeightField(shading []float32, w, h, blurPasses int, zScale float32) []float32 {
	height := append([]float32(nil), shading...)
	for i := 0; i < blurPasses; i++ {
		height = boxBlur(height, w, h)
	}
	var mn, mx float32 = height[0], height[0]
	for _, v := range height {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	rng := mx - mn
	if rng < 1e-6 {
		rng = 1
	}
	for p := range height {
		height[p] = ((height[p] - mn) / rng) * zScale
	}
	return height
}

// Normals 用中心差分（Sobel 的平滑版）从高度场求每个像素的表面法线。
// strength 控制几何陡峭程度，越大则方向光照产生的明暗对比越强。
func Normals(height []float32, w, h int, strength float32) []Vec3 {
	normals := make([]Vec3, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			xl, xr := clampi(x-1, 0, w-1), clampi(x+1, 0, w-1)
			yt, yb := clampi(y-1, 0, h-1), clampi(y+1, 0, h-1)
			dhdx := (height[y*w+xr] - height[y*w+xl]) * 0.5
			dhdy := (height[yb*w+x] - height[yt*w+x]) * 0.5
			normals[y*w+x] = Vec3{
				X: -strength * dhdx,
				Y: -strength * dhdy,
				Z: 1,
			}.normalized()
		}
	}
	return normals
}
