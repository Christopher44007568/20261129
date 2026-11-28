package main

// Relight 在固定的反照率上施加新的方向光照。
//
// 关键点：albedo 永远按原像素坐标读取，三个输出共享同一张颜色纹理，
// 所以纹理不会发生任何位移；变化的只有 shading（法线方向权重 + 遮挡），
// 阴影因此跟随灯光移动。
func Relight(albedo *Image, irradiance []float32, ambient, exposure float32) *Image {
	out := newImage(albedo.W, albedo.H)
	for p := 0; p < albedo.W*albedo.H; p++ {
		shade := exposure * (ambient + irradiance[p])
		i := p * 3
		out.Pix[i] = clampf(albedo.Pix[i]*shade, 0, 1)
		out.Pix[i+1] = clampf(albedo.Pix[i+1]*shade, 0, 1)
		out.Pix[i+2] = clampf(albedo.Pix[i+2]*shade, 0, 1)
	}
	return out
}

// mean 计算单通道图的均值。
func mean(v []float32) float32 {
	var s float32
	for _, x := range v {
		s += x
	}
	return s / float32(len(v))
}

// MatchExposure 计算一个曝光系数，使新光照的平均明暗与原始明暗一致，
// 保证三张图整体亮度可比，差异只体现在光向与阴影上。
func MatchExposure(originalShading, irradiance []float32, ambient float32) float32 {
	target := mean(originalShading)
	current := mean(irradiance) + ambient
	if current < 1e-6 {
		return 1
	}
	return target / current
}
