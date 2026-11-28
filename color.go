package main

import "math"

// sRGB 传输函数：编码值 -> 线性光。所有光照计算都在线性空间进行，
// 这样阴影与明暗才是物理量，而不是被 gamma 扭曲的显示值。
func srgbToLinear(c float32) float32 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return float32(math.Pow(float64((c+0.055)/1.055), 2.4))
}

// 线性光 -> sRGB 编码值，结果裁剪到 [0,1]。
func linearToSRGB(c float32) float32 {
	if c <= 0.0 {
		return 0
	}
	if c >= 1.0 {
		return 1
	}
	if c <= 0.0031308 {
		return c * 12.92
	}
	return float32(1.055*math.Pow(float64(c), 1.0/2.4) - 0.055)
}

// Rec.709 亮度（线性空间）。
func luminance(r, g, b float32) float32 {
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func clampf(x, lo, hi float32) float32 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func clampi(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
