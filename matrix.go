package main

import "math"

// 矩阵约定：行主序 4x4，列向量变换 v' = M * v。

// Identity 返回单位矩阵。
func Identity() [16]float64 {
	return [16]float64{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	}
}

// Translation 构造平移矩阵。
func Translation(x, y, z float64) [16]float64 {
	m := Identity()
	m[3], m[7], m[11] = x, y, z
	return m
}

// Mul 计算 a*b（先应用 b，再应用 a）。
func Mul(a, b [16]float64) [16]float64 {
	var r [16]float64
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			sum := 0.0
			for k := 0; k < 4; k++ {
				sum += a[i*4+k] * b[k*4+j]
			}
			r[i*4+j] = sum
		}
	}
	return r
}

// Det 计算 4x4 矩阵行列式（按首行余子式展开）。
func Det(m [16]float64) float64 {
	det3 := func(a [9]float64) float64 {
		return a[0]*(a[4]*a[8]-a[5]*a[7]) -
			a[1]*(a[3]*a[8]-a[5]*a[6]) +
			a[2]*(a[3]*a[7]-a[4]*a[6])
	}
	var minor func(row, col int) [9]float64
	minor = func(row, col int) [9]float64 {
		var a [9]float64
		n := 0
		for i := 0; i < 4; i++ {
			if i == row {
				continue
			}
			for j := 0; j < 4; j++ {
				if j == col {
					continue
				}
				a[n] = m[i*4+j]
				n++
			}
		}
		return a
	}
	d := 0.0
	for j := 0; j < 4; j++ {
		c := det3(minor(0, j))
		if j%2 == 1 {
			c = -c
		}
		d += m[j] * c
	}
	return d
}

// Inverse 用伴随矩阵法求逆；奇异时返回 false。
func Inverse(m [16]float64) ([16]float64, bool) {
	det3 := func(a [9]float64) float64 {
		return a[0]*(a[4]*a[8]-a[5]*a[7]) -
			a[1]*(a[3]*a[8]-a[5]*a[6]) +
			a[2]*(a[3]*a[7]-a[4]*a[6])
	}
	minor := func(row, col int) [9]float64 {
		var a [9]float64
		n := 0
		for i := 0; i < 4; i++ {
			if i == row {
				continue
			}
			for j := 0; j < 4; j++ {
				if j == col {
					continue
				}
				a[n] = m[i*4+j]
				n++
			}
		}
		return a
	}
	d := Det(m)
	if math.Abs(d) < 1e-12 {
		return Identity(), false
	}
	var inv [16]float64
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			c := det3(minor(i, j))
			if (i+j)%2 == 1 {
				c = -c
			}
			inv[j*4+i] = c / d // 转置得到伴随矩阵
		}
	}
	return inv, true
}

// AlmostEqual 在容差内比较两个矩阵。
func AlmostEqual(a, b [16]float64, eps float64) bool {
	for i := 0; i < 16; i++ {
		if math.Abs(a[i]-b[i]) > eps {
			return false
		}
	}
	return true
}
