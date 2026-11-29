package main

import (
	"math"
	"runtime"
	"sync"
)

type MipLevel struct {
	Level      int
	W, H       int
	Roughness  float64
	Alpha      float64
	Image      *EnvImage
	MeanRGB    Vec3
	MeanLum    float64
	PeakLum    float64
	EnergyErr  float64
	EnergyGain float64
}

type MipChain struct {
	Levels   []*MipLevel
	Source   *EnvImage
	SourceMe Vec3
	SourceLm float64
}

func roughnessToAlpha(r float64) float64 {
	if r <= 0 {
		return 1e-5
	}
	return maxf(r*r, 1e-5)
}

func prefilterDirection(src *EnvImage, n Vec3, alpha float64, samples int, seed uint32) Vec3 {
	t, b := orthonormalBasis(n)
	var sum Vec3
	var weightSum float64
	nSamples := uint32(samples)
	for i := uint32(0); i < nSamples; i++ {
		u1, u2 := hammersley(i, nSamples, seed)
		h := sampleGGX(n, t, b, alpha, u1, u2)
		l := n.Scale(-1).Add(h.Scale(2 * n.Dot(h))).Normalize()
		ndl := n.Dot(l)
		if ndl <= 0 {
			continue
		}
		c := src.SampleDir(l)
		sum = sum.Add(c.Scale(ndl))
		weightSum += ndl
	}
	if weightSum <= 1e-12 {
		return src.SampleDir(n)
	}
	return sum.Scale(1 / weightSum)
}

func prefilterImage(src *EnvImage, w, h int, alpha float64, samples int, seedBase uint32) *EnvImage {
	out := newEnvImage(w, h)
	workers := runtime.GOMAXPROCS(0)
	if workers > h {
		workers = h
	}
	var wg sync.WaitGroup
	jobs := make(chan int)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range jobs {
				for x := 0; x < w; x++ {
					u := (float64(x) + 0.5) / float64(w)
					v := (float64(y) + 0.5) / float64(h)
					n := uvToDir(u, v)
					seed := hash32(seedBase ^ uint32(x*73856093) ^ uint32(y*19349663))
					out.Set(x, y, prefilterDirection(src, n, alpha, samples, seed))
				}
			}
		}()
	}
	for y := 0; y < h; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return out
}

func prefilterQuadrature(src *EnvImage, w, h int, alpha float64) *EnvImage {
	out := newEnvImage(w, h)
	dirs := make([]Vec3, src.W*src.H)
	solid := make([]float64, src.W*src.H)
	for y := 0; y < src.H; y++ {
		sa := src.TexelSolidAngle(0, y)
		v := (float64(y) + 0.5) / float64(src.H)
		for x := 0; x < src.W; x++ {
			u := (float64(x) + 0.5) / float64(src.W)
			dirs[y*src.W+x] = uvToDir(u, v)
			solid[y*src.W+x] = sa
		}
	}
	a2 := alpha * alpha

	workers := runtime.GOMAXPROCS(0)
	if workers > h {
		workers = h
	}
	var wg sync.WaitGroup
	jobs := make(chan int)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range jobs {
				v := (float64(y) + 0.5) / float64(h)
				for x := 0; x < w; x++ {
					u := (float64(x) + 0.5) / float64(w)
					n := uvToDir(u, v)
					var sum Vec3
					var wsum float64
					for i := range dirs {
						ndl := n.Dot(dirs[i])
						if ndl <= 0 {
							continue
						}
						ndh2 := 0.5 * (1 + ndl)
						denom := ndh2*(a2-1) + 1
						d := a2 / (math.Pi * denom * denom)
						weight := d * ndl * solid[i]
						sum = sum.Add(src.Px[i].Scale(weight))
						wsum += weight
					}
					if wsum > 1e-15 {
						out.Set(x, y, sum.Scale(1/wsum))
					}
				}
			}
		}()
	}
	for y := 0; y < h; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return out
}

func energyNormalize(img *EnvImage, target Vec3) float64 {
	meanLum := img.MeanLuminance()
	if meanLum <= 1e-15 {
		return 1
	}
	gain := luminance(target) / meanLum
	img.Scale(gain)
	return gain
}

func buildMipChain(src *EnvImage, levels, samples int) *MipChain {
	chain := &MipChain{
		Source:   src,
		SourceMe: src.MeanRGB(),
		SourceLm: src.MeanLuminance(),
	}
	chain.Levels = make([]*MipLevel, levels)

	base := &MipLevel{
		Level:     0,
		W:         src.W,
		H:         src.H,
		Roughness: 0,
		Alpha:     roughnessToAlpha(0),
		Image:     src,
	}
	base.MeanRGB = src.MeanRGB()
	base.MeanLum = luminance(base.MeanRGB)
	base.PeakLum = src.PeakLuminance()
	base.EnergyErr = math.Abs(base.MeanLum-chain.SourceLm) / chain.SourceLm
	chain.Levels[0] = base
	pyramid := []*EnvImage{src}
	for i := 1; i < levels; i++ {
		pyramid = append(pyramid, boxDownsample(pyramid[i-1]))
	}

	for level := 1; level < levels; level++ {
		w := src.W >> level
		h := src.H >> level
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		rough := float64(level) / float64(levels-1)
		alpha := roughnessToAlpha(rough)
		var img *EnvImage
		if level == 1 {
			img = prefilterImage(src, w, h, alpha, samples, uint32(0xa511e9b3+level*0x9e3779b9))
		} else {
			img = prefilterQuadrature(pyramid[level-1], w, h, alpha)
		}
		gain := energyNormalize(img, chain.SourceMe)
		if level == levels-1 {
			for i := range img.Px {
				img.Px[i] = chain.SourceMe
			}
		}
		m := &MipLevel{
			Level:      level,
			W:          w,
			H:          h,
			Roughness:  rough,
			Alpha:      alpha,
			Image:      img,
			EnergyGain: gain,
		}
		m.MeanRGB = img.MeanRGB()
		m.MeanLum = luminance(m.MeanRGB)
		m.PeakLum = img.PeakLuminance()
		m.EnergyErr = math.Abs(m.MeanLum-chain.SourceLm) / chain.SourceLm
		chain.Levels[level] = m
	}
	return chain
}

func boxDownsample(src *EnvImage) *EnvImage {
	w := maxInt(1, src.W/2)
	h := maxInt(1, src.H/2)
	out := newEnvImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sum Vec3
			var wsum float64
			for oy := 0; oy < 2; oy++ {
				for ox := 0; ox < 2; ox++ {
					sx := minInt(src.W-1, x*2+ox)
					sy := minInt(src.H-1, y*2+oy)
					sa := src.TexelSolidAngle(sx, sy)
					sum = sum.Add(src.At(sx, sy).Scale(sa))
					wsum += sa
				}
			}
			out.Set(x, y, sum.Scale(1/wsum))
		}
	}
	energyNormalize(out, src.MeanRGB())
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
