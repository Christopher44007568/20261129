package impostor

import (
	"image"
	"math"
)

type Lighting struct {
	KeyDir    Vec3
	FillDir   Vec3
	RimDir    Vec3
	KeyColor  Color
	FillColor Color
	Ambient   Color
}

func DefaultLighting() Lighting {
	return Lighting{
		KeyDir:    V3(-0.48, 0.78, 0.60).Normalize(),
		FillDir:   V3(0.72, 0.22, 0.46).Normalize(),
		RimDir:    V3(0.20, 0.55, -0.82).Normalize(),
		KeyColor:  C(1.00, 0.92, 0.78),
		FillColor: C(0.30, 0.46, 0.68),
		Ambient:   C(0.16, 0.20, 0.24),
	}
}

func schlick(base, cosine float64) float64 {
	return base + (1-base)*math.Pow(1-clamp(cosine, 0, 1), 5)
}

func toneMap(c Color) Color {
	x := func(v float64) float64 {
		v = math.Max(v, 0)
		return (v * (2.51*v + 0.03)) / (v*(2.43*v+0.59) + 0.14)
	}
	return C(x(c.R), x(c.G), x(c.B))
}

func shadeSample(s Sample, world, eye Vec3, light Lighting) Color {
	n := s.Normal.Normalize()
	v := eye.Sub(world).Normalize()
	keyL := light.KeyDir
	fillL := light.FillDir
	rimL := light.RimDir
	ndv := math.Max(n.Dot(v), 0)
	ndl := math.Max(n.Dot(keyL), 0)
	ndf := math.Max(n.Dot(fillL), 0)
	ndr := math.Max(n.Dot(rimL), 0)

	rough := clamp(float64(s.Roughness), 0.05, 1)
	metal := clamp(float64(s.Metallic), 0, 1)
	specStrength := clamp(float64(s.Specular), 0, 1)
	shininess := clamp(2/(rough*rough*rough*rough)-2, 6, 320)

	ambient := light.Ambient.Scale(0.55 + 0.45*math.Max(n.Y, 0))
	diffuse := s.Base.Scale((1 - metal*0.78) * (1 - metal*0.20))
	direct := light.KeyColor.Scale(ndl * 1.10).Add(light.FillColor.Scale(ndf * 0.34))
	col := ambient.Mul(s.Base).Add(diffuse.Mul(direct))

	hKey := keyL.Add(v).Normalize()
	hFill := fillL.Add(v).Normalize()
	nhk := math.Max(n.Dot(hKey), 0)
	nhf := math.Max(n.Dot(hFill), 0)
	f0 := 0.045*(1-metal) + metal
	fresnel := schlick(f0, ndv)
	specTint := C(1, 1, 1).Lerp(s.Base, metal)
	keySpec := math.Pow(nhk, shininess) * specStrength * (0.8 + 2.4*fresnel) * 2.0
	fillSpec := math.Pow(nhf, shininess*0.8) * specStrength * (0.15 + 0.7*fresnel) * 0.35
	rim := math.Pow(1-ndv, 3) * ndr * 0.34 * specStrength
	col = col.Add(specTint.Scale(keySpec + fillSpec + rim))

	return toneMap(col.Clamp())
}

type ShadedImage struct {
	Width, Height int
	Pix           []uint8
	Coverage      []float32
	Depth         []float32
}

func (img *ShadedImage) NRGBA() *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, img.Width, img.Height))
	copy(dst.Pix, img.Pix)
	return dst
}

func ShadeGBuffer(gb *GBuffer, cam Camera, light Lighting) *ShadedImage {
	out := &ShadedImage{
		Width:    gb.Width,
		Height:   gb.Height,
		Pix:      make([]uint8, gb.Width*gb.Height*4),
		Coverage: append([]float32(nil), gb.Coverage...),
		Depth:    make([]float32, len(gb.Samples)),
	}
	for y := 0; y < gb.Height; y++ {
		for x := 0; x < gb.Width; x++ {
			idx := y*gb.Width + x
			cov := gb.Coverage[idx]
			if cov <= 0 {
				continue
			}
			s := gb.Samples[idx]
			out.Depth[idx] = s.Depth
			world := cam.WorldAtDepth(x, y, float64(s.Depth))
			col := shadeSample(s, world, cam.Position, light)
			r, g, b := col.SRGB()
			out.Pix[idx*4+0] = r
			out.Pix[idx*4+1] = g
			out.Pix[idx*4+2] = b
			out.Pix[idx*4+3] = uint8(clamp(float64(cov)*255+0.5, 0, 255))
		}
	}
	return out
}
