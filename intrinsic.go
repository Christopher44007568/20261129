package main

import "math"

// edgeAwareSmooth 是一个迭代的保边滤波器（域变换/双边滤波的简化形式）。
// 它只在亮度相近的像素间扩散，因此会抹平纹理内部的细小明暗变化，
// 但保留物体轮廓处的强边缘 —— 这正是区分"光照"与"纹理"所需要的。
func edgeAwareSmooth(lum []float32, w, h, iterations int, sigmaSpatial, sigmaRange float32) []float32 {
	cur := append([]float32(nil), lum...)
	next := make([]float32, len(lum))

	rangeWeight := func(diff float32) float32 {
		d := diff / sigmaRange
		return float32(math.Exp(-0.5 * float64(d*d)))
	}

	for it := 0; it < iterations; it++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p := y*w + x
				center := cur[p]
				var sum, wsum float32
				for dy := -1; dy <= 1; dy++ {
					yy := clampi(y+dy, 0, h-1)
					for dx := -1; dx <= 1; dx++ {
						xx := clampi(x+dx, 0, w-1)
						q := yy*w + xx
						spatial := float32(dx*dx + dy*dy)
						ws := float32(math.Exp(-0.5 * float64(spatial) / float64(sigmaSpatial*sigmaSpatial)))
						wr := rangeWeight(cur[q] - center)
						weight := ws * wr
						sum += cur[q] * weight
						wsum += weight
					}
				}
				next[p] = sum / wsum
			}
		}
		cur, next = next, cur
	}
	return cur
}

// Decompose 把输入图像拆成：
//   - albedo：反照率（颜色纹理），逐像素与原图对齐，不随灯光移动；
//   - shading：单通道明暗（光照 + 几何的乘积，已被归一化到均值 1）。
//
// 归一化均值保证整体曝光在重光照后保持一致。
func Decompose(im *Image) (albedo *Image, shading []float32) {
	w, h := im.W, im.H
	lum := im.Luminance()

	// 小 sigmaRange 让强边缘（物体轮廓、纹理分界）阻断扩散，
	// 多轮迭代把低频光照场从高频纹理里干净地分离出来。
	shading = edgeAwareSmooth(lum, w, h, 12, 1.0, 0.04)

	var mean float32
	for _, v := range shading {
		mean += v
	}
	mean /= float32(len(shading))

	albedo = newImage(w, h)
	for p := 0; p < w*h; p++ {
		s := shading[p]/mean + 1e-4
		i := p * 3
		albedo.Pix[i] = clampf(im.Pix[i]/s, 0, 1)
		albedo.Pix[i+1] = clampf(im.Pix[i+1]/s, 0, 1)
		albedo.Pix[i+2] = clampf(im.Pix[i+2]/s, 0, 1)
		shading[p] = shading[p] / mean
	}
	return albedo, shading
}
