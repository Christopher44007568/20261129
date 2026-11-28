package main

import (
	"image"
	"math"
)

// RenderCrests renders the same fixed height field from an oblique camera.
// The perspective makes the peaks readable as a water surface rather than as
// a flat false-color map.
func RenderCrests(field HeightField, size int) *image.RGBA {
	const ss = 2
	w := size * ss
	linear := make([]RGB, w*w)

	cam := Vec3{0, 2.15, 3.35}
	target := Vec3{0, -0.02, 0}
	forward := target.Sub(cam).Normalize()
	right := Vec3{-forward.Z, 0, forward.X}.Normalize()
	up := right.Cross(forward).Normalize()
	toLight := Vec3{-0.48, 0.74, -0.30}.Normalize()
	tanHalfFOV := math.Tan(0.45)

	for py := 0; py < w; py++ {
		sy := 1 - 2*(float64(py)+0.5)/float64(w)
		for px := 0; px < w; px++ {
			sx := 2*(float64(px)+0.5)/float64(w) - 1
			dir := forward.Add(right.Mul(sx * tanHalfFOV)).Add(up.Mul(sy * tanHalfFOV)).Normalize()
			hit, normal, distance, ok := traceHeightfield(field, cam, dir)
			if !ok {
				linear[py*w+px] = RGB{0.003, 0.015, 0.025}
				continue
			}
			linear[py*w+px] = shadeWater(field, hit, normal, distance, dir, toLight)
		}
	}
	return downsampleLinear(linear, w, size)
}

func traceHeightfield(field HeightField, origin, dir Vec3) (Vec3, Vec3, float64, bool) {
	if dir.Y >= -0.015 {
		return Vec3{}, Vec3{}, 0, false
	}
	// The field is bounded well inside +/-0.18.  Those two planes therefore
	// bracket at least one surface crossing for every downward ray.
	lo := (0.18 - origin.Y) / dir.Y
	hi := (-0.18 - origin.Y) / dir.Y
	if hi > 40 {
		hi = 40
	}
	if lo < 0 {
		lo = 0
	}
	fLo := rayHeightDelta(field, origin, dir, lo)
	fHi := rayHeightDelta(field, origin, dir, hi)
	if fLo < 0 || fHi > 0 {
		return Vec3{}, Vec3{}, 0, false
	}
	for i := 0; i < 24; i++ {
		mid := 0.5 * (lo + hi)
		if rayHeightDelta(field, origin, dir, mid) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	t := 0.5 * (lo + hi)
	p := origin.Add(dir.Mul(t))
	return p, field.Normal(p.X, p.Z), t, true
}

func rayHeightDelta(field HeightField, origin, dir Vec3, t float64) float64 {
	p := origin.Add(dir.Mul(t))
	return p.Y - field.At(p.X, p.Z)
}

func shadeWater(field HeightField, p, n Vec3, distance float64, rayDir, toLight Vec3) RGB {
	view := rayDir.Mul(-1)
	cosView := math.Max(n.Dot(view), 0)
	fresnel := 0.018 + 0.982*math.Pow(1-cosView, 5)

	heightNorm := clamp(0.5+field.At(p.X, p.Z)/0.15, 0, 1)
	deep := RGB{0.0020, 0.0180, 0.0340}
	shallow := RGB{0.0180, 0.1700, 0.2000}
	body := mixRGB(deep, shallow, smoothstep(0.10, 0.96, heightNorm))
	body = body.Mul(0.44 + 0.78*math.Max(n.Dot(toLight), 0))

	reflected := reflectDir(rayDir, n)
	sky := skyColor(reflected, toLight)
	half := toLight.Add(view).Normalize()
	ndh := math.Max(n.Dot(half), 0)
	sun := math.Pow(ndh, 210)*3.0 + math.Pow(ndh, 34)*0.075
	crestLight := smoothstep(0.64, 0.96, heightNorm) * math.Max(n.Dot(toLight), 0)

	color := body.Mul(1 - fresnel).Add(sky.Mul(fresnel))
	color = color.Add(RGB{0.72, 0.96, 1.0}.Mul(sun))
	color = color.Add(RGB{0.05, 0.22, 0.24}.Mul(0.12 * crestLight))

	haze := smoothstep(5.8, 17.0, distance)
	color = mixRGB(color, RGB{0.012, 0.055, 0.075}, haze*0.82)
	vignette := 1 - 0.22*math.Pow(distance/15, 0.8)
	color = color.Mul(clamp(vignette, 0.72, 1))
	return toneMapRGB(color)
}

func skyColor(dir, toLight Vec3) RGB {
	up := clamp(dir.Y*0.5+0.5, 0, 1)
	horizon := RGB{0.070, 0.190, 0.230}
	zenith := RGB{0.006, 0.025, 0.055}
	c := mixRGB(horizon, zenith, math.Pow(up, 0.72))
	sunGlow := math.Pow(math.Max(dir.Dot(toLight), 0), 46) * 0.55
	sunCore := math.Pow(math.Max(dir.Dot(toLight), 0), 420) * 2.4
	return c.Add(RGB{0.62, 0.86, 0.90}.Mul(sunGlow + sunCore))
}

func toneMapRGB(c RGB) RGB {
	return RGB{toneMap(c.R), toneMap(c.G), toneMap(c.B)}
}

func downsampleLinear(src []RGB, srcSize, dstSize int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dstSize, dstSize))
	block := srcSize / dstSize
	if block < 1 {
		block = 1
	}
	inv := 1 / float64(block*block)
	for y := 0; y < dstSize; y++ {
		for x := 0; x < dstSize; x++ {
			var sum RGB
			for yy := 0; yy < block; yy++ {
				for xx := 0; xx < block; xx++ {
					c := src[(y*block+yy)*srcSize+x*block+xx]
					sum.R += c.R
					sum.G += c.G
					sum.B += c.B
				}
			}
			c := colorFromLinear(sum.Mul(inv))
			off := dst.PixOffset(x, y)
			dst.Pix[off], dst.Pix[off+1], dst.Pix[off+2], dst.Pix[off+3] = c.R, c.G, c.B, 255
		}
	}
	return dst
}
