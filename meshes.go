package main

import (
	"math"
	"math/rand"
)

var lightDir = Vec3{-0.43, 0.70, 0.56}.Norm()

func treeMesh(obj *SceneObject, lod int, shadow bool) []Triangle {
	rng := rand.New(rand.NewSource(int64(obj.Seed)*977 + int64(lod)*131))
	base := obj.Anchor
	h := obj.Height
	trunkH := h * 0.55
	canopy := base.Add(Vec3{0, h * 0.67, 0})
	radius := h * 0.33
	bark := RGB{0.25 + 0.035*float64(obj.Seed%4), 0.18, 0.105}
	leaf := RGB{0.25, 0.38, 0.135}
	if obj.Seed%3 == 0 {
		leaf = RGB{0.29, 0.39, 0.12}
	}
	out := make([]Triangle, 0, 64)

	sides := [...]int{8, 6, 5, 4}[lod]
	trunkTop := base.Add(Vec3{0.03 * float64(obj.Seed%3-1), trunkH, 0})
	if lod == 3 {
		out = append(out, billboardQuad(base, trunkTop, 0.16, obj.Seed, MatBark, obj.Seed, lod, bark)...)
	} else {
		out = append(out, cylinder(base, trunkTop, 0.16, 0.105, sides, MatBark, lod, bark)...)
	}
	if !shadow && lod <= 1 {
		dirA := Vec3{0.55, 0.82, 0.18}.Norm()
		dirB := Vec3{-0.62, 0.76, -0.2}.Norm()
		out = append(out, cylinder(trunkTop, trunkTop.Add(dirA.Mul(h*0.25)), 0.065, 0.038, 5, MatBark, lod, bark)...)
		out = append(out, cylinder(trunkTop, trunkTop.Add(dirB.Mul(h*0.23)), 0.060, 0.032, 4, MatBark, lod, bark)...)
	}

	cardCount := [...]int{13, 8, 0, 0}[lod]
	for i := 0; i < cardCount; i++ {
		local := canopyDirection(i, cardCount, obj.Seed)
		center := canopy.Add(Vec3{
			local.X * radius * 0.72,
			local.Y * radius * 0.42,
			local.Z * radius * 0.72,
		})
		n := local.Norm()
		if i%4 == 0 {
			n = Vec3{0.9, 0.2, 0.4}.Norm()
		}
		w := radius * (1.16 + 0.22*rng.Float64())
		hh := radius * (0.78 + 0.18*rng.Float64())
		tint := leafTint(leaf, rng, local)
		out = append(out, leafCard(center, n, w, hh, obj.Seed*97+i, MatFoliage, obj.Seed, lod, tint)...)
	}

	if lod == 2 {
		if shadow {
			out = append(out, leafCard(canopy, lightDir, radius*2.30, radius*1.62, obj.Seed*97+4, MatFoliage, obj.Seed, lod, leaf)...)
		} else {
			for i := 0; i < 3; i++ {
				a := float64(i)*2*math.Pi/3 + 0.45
				center := canopy.Add(Vec3{math.Cos(a) * radius * 0.18, 0.05 * float64(i-1), math.Sin(a) * radius * 0.18})
				n := Vec3{math.Cos(a), 0.08, math.Sin(a)}.Norm()
				out = append(out, leafCard(center, n, radius*2.35, radius*1.64, obj.Seed*97+i, MatFoliage, obj.Seed, lod, leaf)...)
			}
		}
	} else if lod == 3 {
		if shadow {
			center := leafCenterForLight(canopy, radius)
			out = append(out, leafCard(center, lightDir, radius*2.45, radius*1.72, obj.Seed*97+4, MatFoliage, obj.Seed, lod, leaf)...)
		} else {
			for i := 0; i < 2; i++ {
				a := 0.3 + float64(i)*1.32
				n := Vec3{math.Cos(a), 0.10, math.Sin(a)}.Norm()
				out = append(out, leafCard(canopy, n, radius*2.42, radius*1.70, obj.Seed*97+i, MatFoliage, obj.Seed, lod, leaf)...)
			}
		}
	}

	if !shadow && lod >= 2 {
		root := base.Add(Vec3{0, 0.06, 0})
		root2 := base.Add(Vec3{0.42, 0.02, 0.24})
		root3 := base.Add(Vec3{-0.32, 0.02, -0.30})
		out = append(out, billboardQuad(root, root2, 0.11, obj.Seed+3, MatBark, obj.Seed, lod, bark)...)
		out = append(out, billboardQuad(root, root3, 0.09, obj.Seed+9, MatBark, obj.Seed, lod, bark)...)
	}
	return out
}

func canopyDirection(i, n, seed int) Vec3 {
	t := (float64(i) + 0.5) / float64(n)
	y := 1 - 2*t
	r := math.Sqrt(math.Max(0, 1-y*y))
	phase := float64(seed%11) * 0.57
	theta := float64(i)*2.399963 + phase
	return Vec3{math.Cos(theta) * r, y, math.Sin(theta) * r}
}

func leafCenterForLight(canopy Vec3, radius float64) Vec3 {
	return canopy.Add(Vec3{0, 0.02, 0})
}

func leafTint(base RGB, rng *rand.Rand, local Vec3) RGB {
	v := 0.78 + 0.28*rng.Float64()
	warm := 0.10 * math.Max(0, local.Y)
	return RGB{
		R: base.R*v + warm,
		G: base.G * v,
		B: base.B*v + 0.025*math.Abs(local.X),
	}
}

func poleMesh(obj *SceneObject, lod int, shadow bool) []Triangle {
	base := obj.Anchor
	top := base.Add(Vec3{0, obj.Height, 0})
	metal := RGB{0.25, 0.27, 0.25}
	tris := make([]Triangle, 0, 32)
	sides := [...]int{10, 7, 5, 4}[lod]
	if lod == 3 {
		strip := billboardQuad(base, top, 0.17, obj.Seed, MatPole, obj.Seed, lod, metal)
		if !shadow {
			armA := top.Add(Vec3{0, -0.38, 0})
			armB := armA.Add(Vec3{-0.72, 0, 0})
			strip = append(strip, billboardQuad(armA, armB, 0.12, obj.Seed+4, MatPole, obj.Seed, lod, metal)...)
		}
		return strip
	}
	tris = append(tris, cylinder(base, top, 0.12, 0.075, sides, MatPole, lod, metal)...)
	if lod <= 2 {
		armY := obj.Height - 0.42
		armA := base.Add(Vec3{-0.72, armY, 0})
		armB := base.Add(Vec3{0.72, armY, 0})
		if lod <= 1 {
			tris = append(tris, boxBeam(armA, armB, 0.055, 0.060, MatPole, lod, metal)...)
		} else {
			tris = append(tris, billboardQuad(armA, armB, 0.09, obj.Seed+4, MatPole, obj.Seed, lod, metal)...)
		}
		lamp := RGB{0.62, 0.56, 0.40}
		tris = append(tris, boxBeam(base.Add(Vec3{0, armY + 0.14, 0}), base.Add(Vec3{0, armY + 0.32, 0}), 0.16, 0.13, MatPole, lod, lamp)...)
	}
	return tris
}

func cylinder(base, top Vec3, r0, r1 float64, sides int, mat MatKind, lod int, tint RGB) []Triangle {
	axis := top.Sub(base)
	if axis.Len() < 1e-8 {
		return nil
	}
	axis = axis.Norm()
	ref := Vec3{1, 0, 0}
	if math.Abs(axis.Dot(ref)) > 0.9 {
		ref = Vec3{0, 0, 1}
	}
	u := axis.Cross(ref).Norm()
	v := axis.Cross(u).Norm()
	out := make([]Triangle, 0, sides*2)
	for s := 0; s < sides; s++ {
		a0 := float64(s) / float64(sides) * 2 * math.Pi
		a1 := float64(s+1) / float64(sides) * 2 * math.Pi
		d0 := u.Mul(math.Cos(a0)).Add(v.Mul(math.Sin(a0)))
		d1 := u.Mul(math.Cos(a1)).Add(v.Mul(math.Sin(a1)))
		b0 := base.Add(d0.Mul(r0))
		b1 := base.Add(d1.Mul(r0))
		t0 := top.Add(d0.Mul(r1))
		t1 := top.Add(d1.Mul(r1))
		out = append(out,
			makeTri(b0, b1, t1, d0, d1, d1, tint, tint, tint, mat, -1, lod),
			makeTri(b0, t1, t0, d0, d1, d0, tint, tint, tint, mat, -1, lod),
		)
	}
	return out
}

func boxBeam(a, b Vec3, w, h float64, mat MatKind, lod int, tint RGB) []Triangle {
	axis := b.Sub(a).Norm()
	side := axis.Cross(Vec3{0, 1, 0}).Norm()
	if side.Len() < 1e-8 {
		side = Vec3{0, 0, 1}
	}
	up := side.Cross(axis).Norm()
	cf := []Vec3{
		a.Add(side.Mul(w)).Add(up.Mul(h)),
		a.Add(side.Mul(w)).Sub(up.Mul(h)),
		a.Sub(side.Mul(w)).Sub(up.Mul(h)),
		a.Sub(side.Mul(w)).Add(up.Mul(h)),
		b.Add(side.Mul(w)).Add(up.Mul(h)),
		b.Add(side.Mul(w)).Sub(up.Mul(h)),
		b.Sub(side.Mul(w)).Sub(up.Mul(h)),
		b.Sub(side.Mul(w)).Add(up.Mul(h)),
	}
	quads := [][4]int{{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}, {4, 5, 6, 7}, {3, 2, 1, 0}}
	out := make([]Triangle, 0, 12)
	for _, q := range quads {
		e1 := cf[q[1]].Sub(cf[q[0]])
		e2 := cf[q[2]].Sub(cf[q[0]])
		n := e1.Cross(e2).Norm()
		out = append(out,
			makeTri(cf[q[0]], cf[q[1]], cf[q[2]], n, n, n, tint, tint, tint, mat, -1, lod),
			makeTri(cf[q[0]], cf[q[2]], cf[q[3]], n, n, n, tint, tint, tint, mat, -1, lod),
		)
	}
	return out
}
