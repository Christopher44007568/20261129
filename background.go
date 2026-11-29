package main

import "math"

var (
	stoneBase   = hex(0x7a7264)
	mortarBase  = hex(0x3a352f)
	frameBase   = hex(0x928776)
	plasterBase = hex(0x393128)
	woodBase    = hex(0x2a1e17)
)

func stoneWall(x, y float64, night bool) V3 {
	const blockW, blockH = 214.0, 84.0
	row := int(math.Floor(y / blockH))
	rowShift := hash01(row, 0, 0x7132)*78 + float64(row%2)*107
	xx := x + rowShift
	col := int(math.Floor(xx / blockW))
	lx := xx - float64(col)*blockW
	ly := y - float64(row)*blockH

	coarse := fbm(x*0.018, y*0.021, 4, 0x9a22)
	fine := fbm(x*0.085, y*0.072, 3, 0x4d71)
	pit := ridgedNoise(x*0.15, y*0.15, 2, 0x1ab3)
	stone := hash01(col, row, 0x3b9a)
	tint := 0.70 + stone*0.52
	c := stoneBase.Mul(tint * (0.72 + coarse*0.40) * (0.91 + fine*0.18))
	c = c.Add(vec(0.018, 0.014, 0.010).Mul(stone))

	joint := math.Min(lx, ly)
	joint = math.Min(joint, blockW-lx)
	joint = math.Min(joint, blockH-ly)
	if joint < 4.2 {
		mortar := mortarBase.Mul(0.74 + 0.45*fine)
		c = mortar
	} else {
		if ly < 11 {
			c = c.Mul(1.03 + 0.18*(1-ly/11))
		}
		if lx < 11 {
			c = c.Mul(1.02 + 0.12*(1-lx/11))
		}
		if ly > blockH-12 || lx > blockW-12 {
			c = c.Mul(0.71 + 0.12*fine)
		}
		if pit > 0.78 {
			c = c.Mul(0.72 + 0.20*fine)
		}
	}

	if night {
		c = c.Mul(0.105)
		c = c.Add(vec(0.0030, 0.0042, 0.0070))
	} else {
		sky := smoothstep(0, float64(imageHeight), y) * 0.045
		c = c.Add(vec(0.010, 0.013, 0.018).Mul(1 - sky))
		c = c.Mul(0.94 + 0.08*(x/float64(imageWidth)))
	}
	return c
}

func frameStone(x, y float64, view WindowView, night bool) V3 {
	u, v := view.UV(x, y)
	dInner := -view.Inner.Clearance(u, v)
	dOuter := view.Outer.Clearance(u, v)
	coarse := fbm(x*0.028, y*0.032, 4, 0x2b71)
	fine := fbm(x*0.13, y*0.12, 3, 0x5d41)
	vein := ridgedNoise(x*0.045, y*0.060, 3, 0x11d7)

	shade := 0.72 + 0.34*coarse + 0.12*(fine-0.5)
	shade *= 0.88 + 0.16*smoothstep(0, 0.045, dOuter)
	shade *= 0.83 + 0.17*smoothstep(0, 0.032, dInner)
	shade *= 0.95 + 0.10*vein
	c := frameBase.Mul(shade)
	c = c.Add(vec(0.022, 0.018, 0.012).Mul(1 - smoothstep(0.02, 0.10, dOuter)))

	ridge := math.Exp(-math.Pow((dInner-0.015)/0.006, 2))
	groove := math.Exp(-math.Pow((dInner-0.030)/0.007, 2))
	c = c.Add(vec(0.030, 0.027, 0.021).Mul(ridge))
	c = c.Mul(1 - 0.24*groove)
	if dInner < 0.010 {
		c = c.Lerp(vec(0.010, 0.009, 0.008), 0.68)
	}
	if dOuter < 0.008 {
		c = c.Mul(0.70)
	}
	if night {
		c = c.Mul(0.16).Add(vec(0.004, 0.004, 0.006))
	}
	return c
}

func plasterWall(x, y float64) V3 {
	coarse := fbm(x*0.0038, y*0.0048, 5, 0x88a1)
	mid := fbm(x*0.021, y*0.018, 4, 0x5c27)
	trowel := ridgedNoise(x*0.009, y*0.025, 3, 0xabc1)
	grain := valueNoise(x*0.37, y*0.31, 0x4e11)
	c := plasterBase.Mul(0.58 + 0.72*coarse + 0.18*(mid-0.5))
	c = c.Add(plasterBase.Mul(0.22 * trowel).Mul(1 - smoothstep(0.2, 0.9, coarse)))
	c = c.Mul(0.96 + 0.08*grain)
	c = c.Add(vec(0.0042, 0.0031, 0.0021).Mul(trowel))
	return c
}

func interiorSurface(x, y float64) V3 {
	if y > 944 {
		board := math.Floor((y - 944) / 18)
		seam := math.Mod(y-944, 18)
		c := woodBase.Mul(0.72 + 0.45*hash01(int(x/260), int(board), 0x4f11))
		c = c.Add(vec(0.013, 0.008, 0.004).Mul(fbm(x*0.018, y*0.07, 3, 0x1777)))
		if seam < 2 || math.Mod(x+float64(int(board)%2)*190, 310) < 3 {
			c = c.Mul(0.52)
		}
		return c
	}
	if y > 916 {
		c := hex(0x4e4437).Mul(0.55 + 0.25*fbm(x*0.03, y*0.12, 3, 0x7c11))
		return c
	}
	return plasterWall(x, y)
}
