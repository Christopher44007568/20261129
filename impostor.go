package impostor

import (
	"math"
)

type Impostor struct {
	Width, Height int
	Yaw, Pitch    float64
	Albedo        []uint8
	Normals       []uint8
	Materials     []uint8
	Coverage      []uint8
	Depth         []uint16
	SDF           []float32
}

func (im *Impostor) sample(i int) Sample {
	r, s, m := unpackMaterial(im.Materials[i])
	return Sample{
		Base:      im.sampleAlbedo(i),
		Normal:    im.sampleNormal(i),
		Roughness: float32(r),
		Specular:  float32(s),
		Metallic:  float32(m),
		Depth:     float32(im.sampleDepth(i)),
		Material:  im.Materials[i],
	}
}

func (im *Impostor) ToGBuffer() *GBuffer {
	gb := &GBuffer{
		Width:    im.Width,
		Height:   im.Height,
		Samples:  make([]Sample, im.Width*im.Height),
		Coverage: make([]float32, im.Width*im.Height),
	}
	for i := range gb.Coverage {
		cov := float32(im.Coverage[i]) / 255
		gb.Coverage[i] = cov
		if cov > 0 {
			gb.Samples[i] = im.sample(i)
		}
	}
	return gb
}

func CaptureImpostor(gb *GBuffer, yaw, pitch float64) *Impostor {
	n := gb.Width * gb.Height
	imp := &Impostor{
		Width:     gb.Width,
		Height:    gb.Height,
		Yaw:       yaw,
		Pitch:     pitch,
		Albedo:    make([]uint8, n*3),
		Normals:   make([]uint8, n*2),
		Materials: make([]uint8, n),
		Coverage:  make([]uint8, n),
		Depth:     make([]uint16, n),
	}
	for i := 0; i < n; i++ {
		cov := gb.Coverage[i]
		imp.Coverage[i] = uint8(clamp(float64(cov)*255+0.5, 0, 255))
		if cov <= 0 {
			continue
		}
		s := gb.Samples[i]
		r, g, b := s.Base.SRGB()
		imp.Albedo[i*3+0] = r
		imp.Albedo[i*3+1] = g
		imp.Albedo[i*3+2] = b
		nu, nv := encodeNormalByte(s.Normal)
		imp.Normals[i*2+0] = nu
		imp.Normals[i*2+1] = nv
		imp.Materials[i] = packMaterial(float64(s.Roughness), float64(s.Specular), float64(s.Metallic))
		imp.Depth[i] = uint16(clamp(float64(s.Depth)/64*65535, 0, 65535))
	}
	imp.SDF = computeSDF(imp.Coverage, imp.Width, imp.Height)
	return imp
}

func (im *Impostor) sampleAlbedo(i int) Color {
	lin := func(v uint8) float64 {
		return math.Pow(float64(v)/255, 2.2)
	}
	return C(lin(im.Albedo[i*3]), lin(im.Albedo[i*3+1]), lin(im.Albedo[i*3+2]))
}

func (im *Impostor) sampleNormal(i int) Vec3 {
	return decodeNormalByte(im.Normals[i*2], im.Normals[i*2+1])
}

func (im *Impostor) sampleDepth(i int) float64 {
	return float64(im.Depth[i]) / 65535 * 64
}

func (im *Impostor) normalPreview() *ShadedImage {
	out := &ShadedImage{
		Width:    im.Width,
		Height:   im.Height,
		Pix:      make([]uint8, im.Width*im.Height*4),
		Coverage: make([]float32, im.Width*im.Height),
	}
	for i := range out.Coverage {
		cov := float32(im.Coverage[i]) / 255
		out.Coverage[i] = cov
		if cov <= 0 {
			continue
		}
		n := im.sampleNormal(i)
		r, g, b := C(n.X*0.5+0.5, n.Y*0.5+0.5, n.Z*0.5+0.5).SRGB()
		out.Pix[i*4+0] = r
		out.Pix[i*4+1] = g
		out.Pix[i*4+2] = b
		out.Pix[i*4+3] = uint8(clamp(float64(cov)*255+0.5, 0, 255))
	}
	return out
}

func NormalPreview(gb *GBuffer) *ShadedImage {
	out := &ShadedImage{
		Width:    gb.Width,
		Height:   gb.Height,
		Pix:      make([]uint8, gb.Width*gb.Height*4),
		Coverage: append([]float32(nil), gb.Coverage...),
	}
	for i, cov := range gb.Coverage {
		if cov <= 0 {
			continue
		}
		n := gb.Samples[i].Normal
		r, g, b := C(n.X*0.5+0.5, n.Y*0.5+0.5, n.Z*0.5+0.5).SRGB()
		out.Pix[i*4+0] = r
		out.Pix[i*4+1] = g
		out.Pix[i*4+2] = b
		out.Pix[i*4+3] = uint8(clamp(float64(cov)*255+0.5, 0, 255))
	}
	return out
}
