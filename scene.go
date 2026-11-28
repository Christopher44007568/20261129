package main

import (
	"fmt"
	"math"
	"math/rand"
)

const (
	terrainMinZ  = -4.0
	terrainMaxZ  = 82.0
	terrainHalfX = 26.0
)

func TerrainHeight(x, z float64) float64 {
	return 0.13*math.Sin(0.20*x+0.055*z) +
		0.075*math.Sin(0.055*x-0.17*z) +
		0.035*math.Sin(0.42*x+0.31*z) +
		0.018*math.Sin(1.05*x-0.43*z)
}

func buildTerrain() []Triangle {
	const stepX, stepZ = 1.6, 1.8
	nx := int(math.Ceil(2*terrainHalfX/stepX)) + 1
	nz := int(math.Ceil((terrainMaxZ-terrainMinZ)/stepZ)) + 1
	tris := make([]Triangle, 0, (nx-1)*(nz-1)*2)
	for iz := 0; iz < nz-1; iz++ {
		z0 := terrainMinZ + float64(iz)*stepZ
		z1 := z0 + stepZ
		for ix := 0; ix < nx-1; ix++ {
			x0 := -terrainHalfX + float64(ix)*stepX
			x1 := x0 + stepX
			p00 := Vec3{x0, TerrainHeight(x0, z0), z0}
			p10 := Vec3{x1, TerrainHeight(x1, z0), z0}
			p01 := Vec3{x0, TerrainHeight(x0, z1), z1}
			p11 := Vec3{x1, TerrainHeight(x1, z1), z1}
			mat := MatGround
			midX := (x0 + x1) * 0.5
			if math.Abs(midX) < 2.35 {
				mat = MatPath
			}
			n0 := surfaceNormal(p00, p10, p11)
			n1 := surfaceNormal(p00, p11, p01)
			tint := groundTint(x0, x1, z0, z1, mat)
			tris = append(tris,
				makeTri(p00, p10, p11, n0, n0, n0, tint, tint, tint, mat, -1, 0),
				makeTri(p00, p11, p01, n1, n1, n1, tint, tint, tint, mat, -1, 0),
			)
		}
	}
	return tris
}

func surfaceNormal(a, b, c Vec3) Vec3 {
	n := b.Sub(a).Cross(c.Sub(a)).Norm()
	if n.Y < 0 {
		n = n.Mul(-1)
	}
	if n.Len() < 1e-9 {
		n = Vec3{0, 1, 0}
	}
	return n
}

func groundTint(x0, x1, z0, z1 float64, mat MatKind) RGB {
	x, z := (x0+x1)*0.5, (z0+z1)*0.5
	n := fbmNoise(x*0.20, z*0.20, 77)
	if mat == MatPath {
		return RGB{0.34 + 0.06*n, 0.30 + 0.05*n, 0.23 + 0.035*n}
	}
	edge := smoothstep(2.35, 3.15, math.Abs(x))
	return RGB{
		R: (0.19 + 0.07*n) * (0.65 + 0.35*edge),
		G: (0.30 + 0.10*n) * (0.72 + 0.28*edge),
		B: (0.105 + 0.035*n) * (0.75 + 0.25*edge),
	}
}

func makeTri(a, b, c Vec3, na, nb, nc Vec3, ca, cb, cc RGB, mat MatKind, object, lod int) Triangle {
	return Triangle{
		V: [3]Vertex{
			{Pos: a, Normal: na, Tint: ca},
			{Pos: b, Normal: nb, Tint: cb},
			{Pos: c, Normal: nc, Tint: cc},
		},
		Mat: mat, Object: object, LOD: lod,
	}
}

func buildScene(seed int64) ([]*SceneObject, []Triangle) {
	rng := rand.New(rand.NewSource(seed))
	objects := make([]*SceneObject, 0, 24)
	for i := 0; i < 24; i++ {
		side := -1.0
		if i%2 == 1 {
			side = 1.0
		}
		lane := float64(i / 2)
		z := 4.8 + lane*3.25 + 0.35*float64(rng.Intn(3)-1)
		name := fmt.Sprintf("tree-%d", i+1)
		kind := KindTree
		x := side * (5.35 + 0.55*float64(i%3))
		y := TerrainHeight(x, z)
		height := 3.15 + 0.72*rng.Float64()
		if i%3 == 2 {
			name = fmt.Sprintf("pole-%d", i+1)
			kind = KindPole
			x = side * (3.45 + 0.18*rng.Float64())
			height = 4.85 + 0.22*rng.Float64()
			y = TerrainHeight(x, z)
		}
		obj := &SceneObject{
			Name: name, Kind: kind, Anchor: Vec3{x, y, z},
			Seed: i + 1, Height: height,
		}
		if kind == KindTree {
			buildTreeLODs(obj)
		} else {
			buildPoleLODs(obj)
		}
		objects = append(objects, obj)
	}
	return objects, buildTerrain()
}

func buildTreeLODs(obj *SceneObject) {
	for lod := 0; lod < 4; lod++ {
		obj.ViewLODs[lod] = &Mesh{Tris: treeMesh(obj, lod, false)}
		obj.ShadowLODs[lod] = &Mesh{Tris: treeMesh(obj, lod, true)}
	}
}

func buildPoleLODs(obj *SceneObject) {
	for lod := 0; lod < 4; lod++ {
		obj.ViewLODs[lod] = &Mesh{Tris: poleMesh(obj, lod, false)}
		obj.ShadowLODs[lod] = &Mesh{Tris: poleMesh(obj, lod, true)}
	}
}
