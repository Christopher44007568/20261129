package main

import (
	"math"
	"math/rand"
)

type cardPoint struct {
	center Vec3
	width  float64
	normal Vec3
	uvV    float64
	tint   Vec3
}

func buildCardStrip(points []cardPoint, widthDir Vec3, mat material) []triangle {
	if len(points) < 2 {
		return nil
	}
	widthDir = widthDir.Norm()
	out := make([]triangle, 0, (len(points)-1)*2)
	for i := 0; i < len(points)-1; i++ {
		a, b := points[i], points[i+1]
		an, bn := a.normal, b.normal
		if an.Len() < 1e-9 {
			an = widthDir.Cross(b.center.Sub(a.center)).Norm()
		}
		if bn.Len() < 1e-9 {
			bn = widthDir.Cross(b.center.Sub(a.center)).Norm()
		}
		al := vertex{pos: a.center.Sub(widthDir.Mul(a.width * 0.5)), uv: Vec2{0, a.uvV}, norm: an, tint: a.tint}
		ar := vertex{pos: a.center.Add(widthDir.Mul(a.width * 0.5)), uv: Vec2{1, a.uvV}, norm: an, tint: a.tint}
		bl := vertex{pos: b.center.Sub(widthDir.Mul(b.width * 0.5)), uv: Vec2{0, b.uvV}, norm: bn, tint: b.tint}
		br := vertex{pos: b.center.Add(widthDir.Mul(b.width * 0.5)), uv: Vec2{1, b.uvV}, norm: bn, tint: b.tint}
		out = append(out,
			makeTriangle(al, ar, br, mat),
			makeTriangle(al, br, bl, mat),
		)
	}
	return out
}

func clampToGround(p Vec3, lift float64) Vec3 {
	floor := terrainHeight(p.X, p.Z) + lift
	if p.Y < floor {
		p.Y = floor
	}
	return p
}

func grassBlade(rng *rand.Rand, base Vec3, yaw, height, width, lean float64, tint Vec3) []triangle {
	dir := Vec3{math.Cos(yaw), 0, math.Sin(yaw)}
	widthDir := Vec3{-math.Sin(yaw), 0, math.Cos(yaw)}
	const segments = 5
	pts := make([]cardPoint, 0, segments+1)
	for i := 0; i <= segments; i++ {
		t := float64(i) / segments
		sway := 0.025 * math.Sin(t*4.8+yaw*3.1) * t
		p := base.
			Add(Vec3{0, height * t, 0}).
			Add(dir.Mul(lean * height * t * t)).
			Add(widthDir.Mul(sway))
		p = clampToGround(p, 0.006)
		tan := dir.Mul(2 * lean * height * t).
			Add(Vec3{0, height, 0}).
			Add(widthDir.Mul(0.025 * math.Cos(t*4.8+yaw*3.1)))
		n := widthDir.Cross(tan).Norm()
		tipTint := Vec3{
			lerp(tint.X, 0.43, 0.42*t),
			lerp(tint.Y, 0.50, 0.32*t),
			lerp(tint.Z, 0.13, 0.35*t),
		}
		pts = append(pts, cardPoint{
			center: p,
			width:  width,
			normal: n,
			uvV:    t,
			tint:   tipTint,
		})
	}
	return buildCardStrip(pts, widthDir, matGrassLeaf)
}

func broadLeaf(rng *rand.Rand, root Vec3, yaw, length, width, rise, droop float64, tint Vec3) []triangle {
	dir := Vec3{math.Cos(yaw), 0, math.Sin(yaw)}
	widthDir := Vec3{-math.Sin(yaw), 0, math.Cos(yaw)}
	const segments = 4
	pts := make([]cardPoint, 0, segments+1)
	for i := 0; i <= segments; i++ {
		t := float64(i) / segments
		p := root.
			Add(dir.Mul(length * t)).
			Add(Vec3{0, rise*math.Sin(math.Pi*t) - droop*t*t, 0})
		p = clampToGround(p, 0.008)
		tan := dir.Mul(length).
			Add(Vec3{0, rise*math.Pi*math.Cos(math.Pi*t) - 2*droop*t, 0})
		n := widthDir.Cross(tan).Norm()
		if n.Y < 0 {
			n = n.Mul(-1)
		}
		shade := 0.78 + 0.22*t
		leafTint := tint.Mul(shade)
		pts = append(pts, cardPoint{
			center: p,
			width:  width,
			normal: n,
			uvV:    t,
			tint:   leafTint,
		})
	}
	return buildCardStrip(pts, widthDir, matBroadLeaf)
}

func stem(base Vec3, top Vec3, radius float64, sides int) []triangle {
	if sides < 3 {
		sides = 3
	}
	axis := top.Sub(base).Norm()
	ref := Vec3{1, 0, 0}
	if math.Abs(axis.Dot(ref)) > 0.9 {
		ref = Vec3{0, 0, 1}
	}
	u := axis.Cross(ref).Norm()
	v := axis.Cross(u).Norm()
	rings := [][]Vec3{make([]Vec3, sides+1), make([]Vec3, sides+1)}
	normals := [][]Vec3{make([]Vec3, sides+1), make([]Vec3, sides+1)}
	for s := 0; s <= sides; s++ {
		a := float64(s) / float64(sides) * 2 * math.Pi
		d := u.Mul(math.Cos(a)).Add(v.Mul(math.Sin(a)))
		rings[0][s] = base.Add(d.Mul(radius))
		rings[1][s] = top.Add(d.Mul(radius * 0.55))
		normals[0][s] = d
		normals[1][s] = d
	}
	tint := Vec3{0.18, 0.25, 0.08}
	tris := make([]triangle, 0, sides*2)
	for s := 0; s < sides; s++ {
		a := vertex{pos: rings[0][s], norm: normals[0][s], tint: tint, uv: Vec2{float64(s) / float64(sides), 0}}
		b := vertex{pos: rings[0][s+1], norm: normals[0][s+1], tint: tint, uv: Vec2{float64(s+1) / float64(sides), 0}}
		c := vertex{pos: rings[1][s+1], norm: normals[1][s+1], tint: tint, uv: Vec2{float64(s+1) / float64(sides), 1}}
		d := vertex{pos: rings[1][s], norm: normals[1][s], tint: tint, uv: Vec2{float64(s) / float64(sides), 1}}
		tris = append(tris, makeTriangle(a, b, c, matStem), makeTriangle(a, c, d, matStem))
	}
	return tris
}

func flowerCard(base Vec3, yaw, size float64, tint Vec3) []triangle {
	widthDir := Vec3{-math.Sin(yaw), 0, math.Cos(yaw)}
	center := base.Add(Vec3{0, size * 0.5, 0})
	n := widthDir.Cross(Vec3{0, 1, 0}).Norm()
	pts := []cardPoint{
		{center: center.Sub(Vec3{0, size * 0.5, 0}), width: size, normal: n, uvV: 0, tint: tint},
		{center: center.Add(Vec3{0, size * 0.5, 0}), width: size, normal: n, uvV: 1, tint: tint},
	}
	return buildCardStrip(pts, widthDir, matFlower)
}

func buildFoliage(rng *rand.Rand) []triangle {
	tris := make([]triangle, 0, 9000)

	for i := 0; i < 260; i++ {
		r := math.Sqrt(rng.Float64()) * 1.55
		a := rng.Float64() * 2 * math.Pi
		x, z := math.Cos(a)*r, math.Sin(a)*r
		base := Vec3{x, terrainHeight(x, z) + 0.012, z}
		yaw := a + jitter(rng, 0.75)
		h := 0.42 + 0.95*rng.Float64()
		if r < 0.4 {
			h += 0.12
		}
		w := 0.085 + 0.055*rng.Float64()
		lean := 0.07 + 0.30*rng.Float64()
		tint := Vec3{
			0.18 + 0.10*rng.Float64(),
			0.34 + 0.13*rng.Float64(),
			0.055 + 0.065*rng.Float64(),
		}
		tris = append(tris, grassBlade(rng, base, yaw, h, w, lean, tint)...)
	}

	for i := 0; i < 90; i++ {
		r := 1.8 + 2.0*rng.Float64()
		a := rng.Float64() * 2 * math.Pi
		x, z := math.Cos(a)*r, math.Sin(a)*r
		base := Vec3{x, terrainHeight(x, z) + 0.010, z}
		tint := Vec3{0.16 + 0.08*rng.Float64(), 0.29 + 0.10*rng.Float64(), 0.045 + 0.04*rng.Float64()}
		tris = append(tris, grassBlade(rng, base, a+jitter(rng, 1.2), 0.25+0.45*rng.Float64(), 0.07+0.04*rng.Float64(), 0.08+0.22*rng.Float64(), tint)...)
	}

	for i := 0; i < 110; i++ {
		r := 0.15 + 3.1*math.Sqrt(rng.Float64())
		a := rng.Float64() * 2 * math.Pi
		x, z := math.Cos(a)*r, math.Sin(a)*r
		root := Vec3{x, terrainHeight(x, z) + 0.012, z}
		tint := Vec3{
			0.17 + 0.09*rng.Float64(),
			0.32 + 0.12*rng.Float64(),
			0.055 + 0.045*rng.Float64(),
		}
		length := 0.11 + 0.21*rng.Float64()
		width := 0.075 + 0.085*rng.Float64()
		rise := 0.025 + 0.075*rng.Float64()
		droop := 0.010 + 0.035*rng.Float64()
		tris = append(tris, broadLeaf(rng, root, rng.Float64()*2*math.Pi, length, width, rise, droop, tint)...)
	}

	for i := 0; i < 20; i++ {
		r := math.Sqrt(rng.Float64()) * 1.35
		a := rng.Float64() * 2 * math.Pi
		x, z := math.Cos(a)*r, math.Sin(a)*r
		bottom := Vec3{x, terrainHeight(x, z) + 0.01, z}
		top := bottom.Add(Vec3{jitter(rng, 0.08), 0.38 + 0.42*rng.Float64(), jitter(rng, 0.08)})
		tris = append(tris, stem(bottom, top, 0.008+0.006*rng.Float64(), 5)...)
		leafCount := 4 + rng.Intn(3)
		phase := rng.Float64() * 2 * math.Pi
		for j := 0; j < leafCount; j++ {
			t := 0.35 + 0.60*float64(j)/float64(leafCount)
			root := bottom.Lerp(top, t)
			yaw := phase + float64(j)*2.399963
			length := 0.22 + 0.18*rng.Float64()
			width := 0.12 + 0.08*rng.Float64()
			rise := 0.035 + 0.12*rng.Float64()
			droop := 0.035 + 0.09*rng.Float64()
			tint := Vec3{
				0.20 + 0.10*rng.Float64(),
				0.38 + 0.13*rng.Float64(),
				0.075 + 0.065*rng.Float64(),
			}
			tris = append(tris, broadLeaf(rng, root, yaw, length, width, rise, droop, tint)...)
		}
	}

	for i := 0; i < 24; i++ {
		r := 0.25 + 1.25*rng.Float64()
		a := rng.Float64() * 2 * math.Pi
		x, z := math.Cos(a)*r, math.Sin(a)*r
		base := Vec3{x, terrainHeight(x, z) + 0.65 + 0.35*rng.Float64(), z}
		tint := Vec3{0.79, 0.72, 0.42}
		if i%3 == 0 {
			tint = Vec3{0.74, 0.51, 0.31}
		}
		tris = append(tris, flowerCard(base, rng.Float64()*math.Pi, 0.065+0.035*rng.Float64(), tint)...)
	}

	return tris
}

func buildScene() []triangle {
	rng := rand.New(rand.NewSource(20261129))
	terrain := buildTerrain()
	foliage := buildFoliage(rng)
	clampFoliageToTerrain(foliage)
	return append(terrain, foliage...)
}

func clampFoliageToTerrain(tris []triangle) {
	clampVertex := func(v *vertex) {
		if v.material == matTerrain {
			return
		}
		floor := terrainHeight(v.pos.X, v.pos.Z) + 0.001
		if v.pos.Y < floor {
			v.pos.Y = floor
		}
	}
	for i := range tris {
		if tris[i].a.material == matTerrain {
			continue
		}
		clampVertex(&tris[i].a)
		clampVertex(&tris[i].b)
		clampVertex(&tris[i].c)
	}
}
