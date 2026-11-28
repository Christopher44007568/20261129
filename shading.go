package main

import (
	"image"
	"image/color"
	"math"
)

func skyColor(ray Vec3) RGB {
	elev := ray.Y
	up := smoothstep(-0.02, 0.58, elev)
	base := mixColor(skyHorizon, skyTop, up)
	cloud := 0.0
	if elev > 0.015 {
		az := math.Atan2(ray.X, ray.Z)
		u := az*2.2 + 7.4
		v := 1.0/(elev+0.12)*1.4 + 0.3
		n := fbmNoise(u*1.6, v*1.15, 901)
		cloud = smoothstep(0.57, 0.73, n) * smoothstep(0.015, 0.16, elev)
		cloud *= 0.34
		base = mixColor(base, RGB{0.83, 0.82, 0.75}, cloud)
	}
	sunAmount := math.Pow(math.Max(0, ray.Dot(lightDir)), 96)
	halo := math.Pow(math.Max(0, ray.Dot(lightDir)), 10)
	base = base.Add(sunColor.Mul(0.60*sunAmount + 0.08*halo))
	return base
}

func shadeSurface(mat MatKind, pos, normal Vec3, uv Vec2, tint RGB, eye Vec3, rig *ShadowRig) RGB {
	if normal.Len() < 1e-9 {
		normal = Vec3{0, 1, 0}
	}
	if mat == MatFoliage {
		view := eye.Sub(pos).Norm()
		if normal.Dot(view) > 0 {
			normal = normal.Mul(-1)
		}
		ndl := math.Max(0, normal.Dot(lightDir))
		back := math.Max(0, -lightDir.Dot(normal))
		light := ambientSky.Mul(0.44).Add(sunColor.Mul(0.90 * ndl))
		light = light.Add(RGB{0.18, 0.22, 0.09}.Mul(back * 0.24))
		leaf := tint.MulRGB(light)
		vein := 0.93 + 0.16*valueNoise(uv.X*28, uv.Y*23, 331)
		return leaf.Mul(vein)
	}
	if mat == MatBark {
		ndl := math.Max(0, normal.Dot(lightDir))
		light := ambientSoil.Mul(0.65).Add(sunColor.Mul(0.55 * ndl))
		return tint.MulRGB(light)
	}
	if mat == MatPole {
		ndl := math.Max(0, normal.Dot(lightDir))
		light := ambientSky.Mul(0.45).Add(sunColor.Mul(0.70 * ndl))
		return tint.MulRGB(light)
	}
	ndl := math.Max(0, normal.Dot(lightDir))
	receiver := rig.receiverPoint(pos, normal, 0.014)
	vis := rig.Visibility(receiver, 0.040)
	light := ambientSky.Mul(0.33).Add(ambientSoil.Mul(0.13))
	light = light.Add(sunColor.Mul(0.94 * ndl * vis))
	col := tint.MulRGB(light)
	if mat == MatPath {
		col = col.Mul(1.06)
	}
	return col
}

func downsampleImage(src []RGB, sw, sh, dw, dh, ss int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, dw, dh))
	inv := 1.0 / float64(ss*ss)
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			acc := RGB{}
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					p := (y*ss+sy)*sw + x*ss + sx
					acc = acc.Add(src[p])
				}
			}
			c := acc.Mul(inv)
			dx := (float64(x)/float64(dw) - 0.5) * 2
			dy := (float64(y)/float64(dh) - 0.5) * 2
			vig := 1 - 0.10*dx*dx - 0.065*dy*dy
			c = c.Mul(1.08 * vig)
			srgb := c.Clamp().LinearToSRGB()
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(math.Round(srgb.R * 255)),
				G: uint8(math.Round(srgb.G * 255)),
				B: uint8(math.Round(srgb.B * 255)),
				A: 255,
			})
		}
	}
	return img
}
