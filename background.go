package main

import "math"

func backgroundColor(u, v, yaw float64, backlit bool) Color {
	t := clamp01(0.5 - 0.5*v)
	top := C(0.020, 0.030, 0.075)
	bottom := C(0.006, 0.009, 0.025)
	base := top.Lerp(bottom, t)

	glowX := 0.02 + 0.10*math.Sin(yaw)
	glowY := 0.27
	dx := (u - glowX) * 1.03
	dy := (v - glowY) * 1.24
	radius := math.Sqrt(dx*dx + dy*dy)
	glow := math.Exp(-radius * (3.4 + 0.5*clamp01(radius)))
	base = base.Add(C(0.105, 0.130, 0.225).Mul(glow))

	horizon := math.Exp(-math.Pow((v+0.15)/0.20, 2))
	base = base.Add(C(0.030, 0.050, 0.085).Mul(horizon * 0.64))

	if backlit {
		warmX := -0.22 + 0.06*math.Sin(yaw*0.7)
		coolX := 0.30 + 0.06*math.Cos(yaw*0.7)
		warm := math.Exp(-math.Sqrt(math.Pow((u-warmX)/0.75, 2)+math.Pow((v-0.28)/0.88, 2)) * 2.5)
		cool := math.Exp(-math.Sqrt(math.Pow((u-coolX)/0.62, 2)+math.Pow((v-0.24)/0.80, 2)) * 2.9)
		base = base.Add(C(0.22, 0.065, 0.025).Mul(warm * 0.70))
		base = base.Add(C(0.020, 0.17, 0.22).Mul(cool * 0.78))
		base = base.Mul(1.10)
	}

	stars := starLayer(u, v, 18+0.5*math.Sin(yaw), yaw*0.055, 0x6a09e667, 0.075)
	stars += starLayer(u, v, 31, yaw*0.085, 0xbb67ae85, 0.050)
	starColor := C(0.46, 0.64, 0.95)
	if backlit {
		starColor = C(0.70, 0.86, 1.00)
	}
	base = base.Add(starColor.Mul(stars * 0.42))

	return base
}

func starLayer(u, v, scale, shift float64, seed uint64, radius float64) float64 {
	fx := (u + shift) * scale
	fy := v * scale
	cx := int(math.Floor(fx))
	cy := int(math.Floor(fy))
	h := hash2i(cx, cy, seed)
	if h&0x3f != 0 {
		return 0
	}
	hx := float64((h>>8)&0xffff) / 65535
	hy := float64((h>>24)&0xffff) / 65535
	bright := 0.25 + 0.75*float64((h>>40)&0xffff)/65535
	px := float64(cx) + 0.15 + 0.70*hx
	py := float64(cy) + 0.15 + 0.70*hy
	d := math.Hypot(fx-px, fy-py)
	s := 1 - smoothstep(radius*0.25, radius*1.35, d)
	return s * s * bright
}

func hash2i(x, y int, seed uint64) uint64 {
	h := uint64(uint32(x))*0x9e3779b97f4a7c15 ^ uint64(uint32(y))*0xc2b2ae3d27d4eb4f ^ seed
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return h
}
