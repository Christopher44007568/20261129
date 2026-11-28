package main

import "math"

var sunDir = Vec3{-0.44, 0.78, 0.44}.Norm()
var sunColor = Vec3{1.10, 0.97, 0.76}

func cutoutAlpha(mat material, uv Vec2) float64 {
	u := clamp(uv.X, 0, 1)
	v := clamp(uv.Y, 0, 1)
	switch mat {
	case matGrassLeaf:
		half := 0.495 * math.Pow(1-v, 0.56)
		tooth := 0.014 * math.Sin(v*73+u*5) * smoothstep(0.08, 0.7, v)
		if v > 0.985 || math.Abs(u-0.5) > half+tooth {
			return 0
		}
		return 1
	case matBroadLeaf:
		half := 0.49 * math.Pow(math.Sin(math.Pi*v), 0.58)
		tooth := 0.013 * math.Sin(v*67)
		if math.Abs(u-0.5) > half+tooth {
			return 0
		}
		return 1
	case matFlower:
		dx := (u - 0.5) * 2
		dy := (v - 0.5) * 2
		r := math.Hypot(dx, dy)
		a := math.Atan2(dy, dx)
		petal := 0.58 + 0.20*math.Abs(math.Cos(a*2.5))
		if r > petal || r < 0.075 {
			return 0
		}
		return 1
	default:
		return 1
	}
}

func leafColor(v vertex) Vec3 {
	u := clamp(v.uv.X, 0, 1)
	vv := clamp(v.uv.Y, 0, 1)
	n := hash2(math.Floor(u*23)+v.tint.X*17, math.Floor(vv*79)+v.tint.Y*11)
	c := v.tint.Mul(0.88 + 0.20*n)

	if v.material == matBroadLeaf {
		vein := math.Abs(u - 0.5)
		if vein < 0.022 {
			c = c.Add(Vec3{0.075, 0.10, 0.035})
		}
		branch := math.Abs(math.Abs(u-0.5) - 0.19*(vv-0.18))
		if branch < 0.009 && vv > 0.18 && vv < 0.82 {
			c = c.Add(Vec3{0.045, 0.060, 0.020})
		}
		c = c.Mul(0.90 + 0.20*vv)
	} else if v.material == matGrassLeaf {
		midrib := math.Abs(u - 0.5)
		if midrib < 0.018 {
			c = c.Add(Vec3{0.035, 0.060, 0.018})
		}
		c = c.Mul(0.92 + 0.12*vv)
	} else {
		c = c.Mul(0.90 + 0.12*n)
	}
	return c
}

func skyColor(dir Vec3) Vec3 {
	horizon := Vec3{0.66, 0.75, 0.81}
	zenith := Vec3{0.20, 0.39, 0.66}
	t := math.Pow(clamp(dir.Y, 0, 1), 0.58)
	c := horizon.Lerp(zenith, t)
	solar := math.Pow(math.Max(dir.Dot(sunDir), 0), 80)
	c = c.Add(Vec3{1.15, 0.86, 0.54}.Mul(solar * 0.75))
	below := smoothstep(0.06, -0.18, dir.Y)
	c = c.Lerp(Vec3{0.22, 0.25, 0.17}, below*0.70)
	return c
}

func shadeTerrain(v vertex, p Vec3) Vec3 {
	n := v.norm.Norm()
	if n.Y < 0 {
		n = n.Mul(-1)
	}
	r := math.Hypot(p.X, p.Z)
	dirt := 1 - smoothstep(0.35, 1.15, r)
	dirt *= 0.30 + 0.11*math.Sin(p.X*9.1+p.Z*7.3)
	base := v.tint.Lerp(Vec3{0.24, 0.19, 0.11}, dirt)

	patch := 0.86 + 0.14*math.Sin(p.X*7.4+p.Z*5.1) + 0.08*math.Sin(p.X*19-p.Z*13)
	detail := 0.5 + 0.5*math.Sin(p.X*29+2.8*math.Sin(p.Z*8.7))*math.Cos(p.Z*24+2.2*math.Sin(p.X*7.3))
	base = base.Mul(0.82 + 0.17*patch + 0.13*detail)
	diff := math.Max(n.Dot(sunDir), 0)
	sky := Vec3{0.26, 0.37, 0.49}
	bounce := Vec3{0.15, 0.18, 0.08}
	ao := 0.68 + 0.32*smoothstep(0.25, 3.6, r)
	light := sky.Mul(0.43).Add(bounce.Mul(0.30)).Add(sunColor.Mul(diff * 0.82))
	return base.MulColor(light).Mul(ao)
}

func bendFoliageNormal(normal, view Vec3) Vec3 {
	n := normal.Norm()
	if n.Dot(view) < 0 {
		n = n.Mul(-1)
	}
	edge := 1 - math.Abs(n.Dot(view))
	bend := clamp(0.22+0.50*edge, 0, 0.72)
	return n.Mul(1 - bend).Add(view.Mul(bend)).Add(Vec3{0, 0.045, 0}).Norm()
}

func shadePlant(v vertex, p Vec3, cameraPos Vec3) Vec3 {
	view := cameraPos.Sub(p).Norm()
	n := v.norm.Norm()
	if n.Dot(view) < 0 {
		n = n.Mul(-1)
	}
	edge := 1 - math.Abs(n.Dot(view))
	bent := bendFoliageNormal(n, view)
	diff := 0.25 + 0.75*math.Max(bent.Dot(sunDir), 0)
	backlight := math.Max(-n.Dot(sunDir), 0)
	translucency := backlight * (0.10 + 0.16*edge)
	ao := 0.67 + 0.33*clamp(v.uv.Y, 0, 1)

	base := leafColor(v)
	switch v.material {
	case matStem:
		base = v.tint.Mul(0.82 + 0.16*hash2(p.X*31, p.Z*29))
		ao = 0.74 + 0.26*clamp(v.uv.Y, 0, 1)
	case matFlower:
		base = v.tint.Mul(0.92 + 0.08*math.Sin(v.uv.X*18))
		ao = 1
	}

	sky := Vec3{0.31, 0.43, 0.55}
	bounce := Vec3{0.18, 0.22, 0.09}
	light := sky.Mul(0.42).Add(bounce.Mul(0.23)).
		Add(sunColor.Mul(diff * 0.88)).
		Add(Vec3{0.18, 0.24, 0.06}.Mul(translucency))
	if v.material == matStem {
		light = light.Mul(0.80)
	}
	return base.MulColor(light).Mul(ao)
}

func shade(v vertex, p Vec3, cameraPos Vec3) Vec3 {
	if v.material == matTerrain {
		return shadeTerrain(v, p)
	}
	return shadePlant(v, p, cameraPos)
}
