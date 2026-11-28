package main

import (
	"math"
	"math/rand"
)

type material uint8

const (
	matTerrain material = iota
	matGrassLeaf
	matBroadLeaf
	matStem
	matFlower
)

type vertex struct {
	pos      Vec3
	uv       Vec2
	norm     Vec3
	tint     Vec3
	material material
}

type triangle struct {
	a, b, c vertex
}

func makeTriangle(a, b, c vertex, mat material) triangle {
	a.material, b.material, c.material = mat, mat, mat
	return triangle{a: a, b: b, c: c}
}

func triangleNormal(a, b, c Vec3) Vec3 {
	return b.Sub(a).Cross(c.Sub(a)).Norm()
}

func terrainHeight(x, z float64) float64 {
	h := 0.075*math.Sin(0.55*x+0.2) + 0.06*math.Cos(0.48*z-0.5)
	h += 0.022 * math.Sin(1.7*x+0.9*z)
	r := math.Hypot(x, z)
	h += 0.10 * smoothstep(2.0, 7.0, r)
	return h
}

func terrainNormal(x, z float64) Vec3 {
	const e = 0.01
	dx := terrainHeight(x+e, z) - terrainHeight(x-e, z)
	dz := terrainHeight(x, z+e) - terrainHeight(x, z-e)
	return Vec3{-dx / (2 * e), 1, -dz / (2 * e)}.Norm()
}

func buildTerrain() []triangle {
	const min, max, step = -9.0, 9.0, 0.40
	n := int((max - min) / step)
	tris := make([]triangle, 0, n*n*2)
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			x0 := min + float64(ix)*step
			z0 := min + float64(iz)*step
			x1, z1 := x0+step, z0+step
			p00 := Vec3{x0, terrainHeight(x0, z0), z0}
			p10 := Vec3{x1, terrainHeight(x1, z0), z0}
			p01 := Vec3{x0, terrainHeight(x0, z1), z1}
			p11 := Vec3{x1, terrainHeight(x1, z1), z1}
			mk := func(p Vec3, u, v float64) vertex {
				return vertex{
					pos:  p,
					uv:   Vec2{u, v},
					norm: terrainNormal(p.X, p.Z),
					tint: Vec3{0.27, 0.32, 0.16},
				}
			}
			tris = append(tris,
				makeTriangle(mk(p00, 0, 0), mk(p10, 1, 0), mk(p11, 1, 1), matTerrain),
				makeTriangle(mk(p00, 0, 0), mk(p11, 1, 1), mk(p01, 0, 1), matTerrain),
			)
		}
	}
	return tris
}

func hash2(x, y float64) float64 {
	s := math.Sin(x*127.1+y*311.7) * 43758.5453
	return s - math.Floor(s)
}

func hash3(x, y, z float64) float64 {
	s := math.Sin(x*127.1+y*311.7+z*74.7) * 43758.5453
	return s - math.Floor(s)
}

func jitter(rng *rand.Rand, amount float64) float64 {
	return (rng.Float64()*2 - 1) * amount
}
