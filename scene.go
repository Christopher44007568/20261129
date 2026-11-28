package main

import "math"

// 合成场景的分辨率。
const (
	sceneW = 320
	sceneH = 240
)

func smoothstep(t float32) float32 {
	t = clampf(t, 0, 1)
	return t * t * (3 - 2*t)
}

// domeHeight 是半球形隆起：高度随半径平滑降到 0。
func domeHeight(x, y, cx, cy, radius, amp float32) float32 {
	dx, dy := (x-cx)/radius, (y-cy)/radius
	r2 := dx*dx + dy*dy
	if r2 >= 1 {
		return 0
	}
	return amp * float32(math.Sqrt(float64(1-r2)))
}

// boxHeight 是带圆角的方形台地。
func boxHeight(x, y, cx, cy, hx, hy, amp float32) float32 {
	dx := float32(math.Abs(float64(x-cx))) - hx
	dy := float32(math.Abs(float64(y-cy))) - hy
	t := 1 - clampf(float32(math.Max(float64(dx), float64(dy)))/12.0, 0, 1)
	if t <= 0 {
		return 0
	}
	return amp * smoothstep(t)
}

// ridgeHeight 是拉长的半圆柱山脊。
func ridgeHeight(x, y, cx, cy, rx, ry, amp float32) float32 {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	r2 := dx*dx + dy*dy
	if r2 >= 1 {
		return 0
	}
	return amp * float32(math.Sqrt(float64(1-r2)))
}

// GenerateScene 构造一张"已拍摄照片"：先解析地定义高度场与带纹理的
// 反照率，再用一盏固定方向光（含遮挡）把明暗烘焙进像素颜色。
func GenerateScene() (*Image, []float32) {
	w, h := sceneW, sceneH
	height := make([]float32, w*h)
	albedo := newImage(w, h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := y*w + x
			fx, fy := float32(x), float32(y)
			dome := domeHeight(fx, fy, 105, 150, 52, 0.9)
			box := boxHeight(fx, fy, 235, 92, 42, 32, 0.7)
			ridge := ridgeHeight(fx, fy, 185, 195, 95, 26, 0.55)
			height[p] = float32(math.Max(float64(dome),
				math.Max(float64(box), float64(ridge))))

			// 反照率纹理：平坦中性地面 + 各物体固有色与细条纹。
			// 地面反照率保持常量，确保地面上出现的任何明暗都只来自
			// 灯光与物体投影，而不是把颜色纹理误当成几何凹凸。
			var r, g, b float32
			r, g, b = 0.68, 0.67, 0.64
			stripe := float32(0.96 + 0.04*math.Sin(float64(fx)*0.18))
			switch {
			case dome > 0:
				r, g, b = 0.78*stripe, 0.32*stripe, 0.28*stripe
			case box > 0:
				r, g, b = 0.30*stripe, 0.55*stripe, 0.78*stripe
			case ridge > 0:
				r, g, b = 0.45*stripe, 0.68*stripe, 0.40*stripe
			}
			albedo.set(x, y, r, g, b)
		}
	}

	height = HeightField(height, w, h, 0, zScale)
	normals := Normals(height, w, h, normalStrength)
	key := MakeLight(-3*math.Pi/4, 0.9, 1.0) // 左上前方主光
	visibility := DirectionalOcclusion(height, w, h, key.Dir, 0.9, 0.6)

	photo := newImage(w, h)
	const ambient = 0.25
	for p := 0; p < w*h; p++ {
		diffuse := clampf(normals[p].dot(key.Dir), 0, 1)
		shade := ambient + key.Strength*diffuse*visibility[p]
		i := p * 3
		photo.Pix[i] = clampf(albedo.Pix[i]*shade, 0, 1)
		photo.Pix[i+1] = clampf(albedo.Pix[i+1]*shade, 0, 1)
		photo.Pix[i+2] = clampf(albedo.Pix[i+2]*shade, 0, 1)
	}
	return photo, height
}
