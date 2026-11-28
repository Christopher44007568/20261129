package main

import (
	"math"
)

func leafCard(center, normal Vec3, w, h float64, seed int, mat MatKind, object int, lod int, tint RGB) []Triangle {
	n := normal.Norm()
	if n.Len() < 1e-8 {
		n = Vec3{0, 1, 0}
	}
	up := Vec3{0, 1, 0}
	right := up.Cross(n).Norm()
	if right.Len() < 1e-8 {
		right = Vec3{1, 0, 0}
	}
	vert := n.Cross(right).Norm()
	p0 := center.Sub(right.Mul(w * 0.5)).Sub(vert.Mul(h * 0.5))
	p1 := center.Add(right.Mul(w * 0.5)).Sub(vert.Mul(h * 0.5))
	p2 := center.Add(right.Mul(w * 0.5)).Add(vert.Mul(h * 0.5))
	p3 := center.Sub(right.Mul(w * 0.5)).Add(vert.Mul(h * 0.5))
	v0 := Vertex{Pos: p0, Normal: n, UV: Vec2{0, 0}, Tint: tint}
	v1 := Vertex{Pos: p1, Normal: n, UV: Vec2{1, 0}, Tint: tint}
	v2 := Vertex{Pos: p2, Normal: n, UV: Vec2{1, 1}, Tint: tint}
	v3 := Vertex{Pos: p3, Normal: n, UV: Vec2{0, 1}, Tint: tint}
	return []Triangle{
		{V: [3]Vertex{v0, v1, v2}, Mat: mat, Object: object, LOD: lod, Seed: seed},
		{V: [3]Vertex{v0, v2, v3}, Mat: mat, Object: object, LOD: lod, Seed: seed},
	}
}

func billboardQuad(a, b Vec3, width float64, seed int, mat MatKind, object int, lod int, tint RGB) []Triangle {
	axis := b.Sub(a).Norm()
	if axis.Len() < 1e-8 {
		return nil
	}
	n := Vec3{-0.68, 0, -0.73}.Norm()
	side := axis.Cross(n).Norm()
	if side.Len() < 1e-8 {
		side = Vec3{1, 0, 0}
	}
	p0 := a.Sub(side.Mul(width * 0.5))
	p1 := a.Add(side.Mul(width * 0.5))
	p2 := b.Add(side.Mul(width * 0.5))
	p3 := b.Sub(side.Mul(width * 0.5))
	v0 := Vertex{Pos: p0, Normal: n, UV: Vec2{0, 0}, Tint: tint}
	v1 := Vertex{Pos: p1, Normal: n, UV: Vec2{1, 0}, Tint: tint}
	v2 := Vertex{Pos: p2, Normal: n, UV: Vec2{1, 1}, Tint: tint}
	v3 := Vertex{Pos: p3, Normal: n, UV: Vec2{0, 1}, Tint: tint}
	return []Triangle{
		{V: [3]Vertex{v0, v1, v2}, Mat: mat, Object: object, LOD: lod, Seed: seed},
		{V: [3]Vertex{v0, v2, v3}, Mat: mat, Object: object, LOD: lod, Seed: seed},
	}
}

func DappleMask(seed int, u, v float64) bool {
	if u < 0 || u > 1 || v < 0 || v > 1 {
		return false
	}
	x := u*2 - 1
	y := v*2 - 1
	ang := math.Atan2(y, x)
	phase := float64(seed%31) * 0.19
	edge := 0.94 + 0.055*math.Sin(5*ang+phase) + 0.035*math.Sin(11*ang+2.7*phase)
	r := math.Hypot(x, y)
	if r > edge {
		return false
	}
	n := fbmNoise(u*6.8+0.31, v*7.1+0.17, uint32(seed*97+13))
	n2 := valueNoise(u*17.3, v*18.1, uint32(seed*193+47))
	if r > edge-0.045 {
		return n > 0.50 && n2 > 0.26
	}
	if n < 0.455 {
		return false
	}
	if n2 < 0.22 && n < 0.52 {
		return false
	}
	return true
}

func DappleVoidRatio(seed, samples int) float64 {
	void := 0
	for y := 0; y < samples; y++ {
		for x := 0; x < samples; x++ {
			u := (float64(x) + 0.5) / float64(samples)
			v := (float64(y) + 0.5) / float64(samples)
			if !DappleMask(seed, u, v) {
				void++
			}
		}
	}
	return float64(void) / float64(samples*samples)
}
