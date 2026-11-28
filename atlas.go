package impostor

import (
	"math"
	"sync"
)

type Atlas struct {
	Width, Height int
	Distance      float64
	Yaws          []float64
	Pitches       []float64
	Frames        []*Impostor
}

type AtlasSpec struct {
	Width, Height int
	YawCount      int
	Pitches       []float64
	Distance      float64
	Supersample   int
	Workers       int
}

func CaptureAtlas(mesh *Mesh, spec AtlasSpec) *Atlas {
	if spec.Width <= 0 {
		spec.Width = 480
	}
	if spec.Height <= 0 {
		spec.Height = 360
	}
	if spec.YawCount < 4 {
		spec.YawCount = 16
	}
	if len(spec.Pitches) == 0 {
		spec.Pitches = []float64{-18, 0, 18}
	}
	if spec.Distance == 0 {
		spec.Distance = 13
	}
	if spec.Supersample <= 0 {
		spec.Supersample = 2
	}
	if spec.Workers <= 0 {
		spec.Workers = 4
	}
	yaws := make([]float64, spec.YawCount)
	for i := range yaws {
		yaws[i] = 360 * float64(i) / float64(spec.YawCount)
	}
	frames := make([]*Impostor, len(spec.Pitches)*len(yaws))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < spec.Workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				pi := idx / len(yaws)
				yi := idx % len(yaws)
				cam := OrbitCamera(yaws[yi], spec.Pitches[pi], spec.Distance, spec.Width, spec.Height)
				gb := RenderGBuffer(mesh, cam, spec.Supersample)
				frames[idx] = CaptureImpostor(gb, yaws[yi], spec.Pitches[pi])
			}
		}()
	}
	for i := range frames {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return &Atlas{
		Width:    spec.Width,
		Height:   spec.Height,
		Distance: spec.Distance,
		Yaws:     yaws,
		Pitches:  append([]float64(nil), spec.Pitches...),
		Frames:   frames,
	}
}

func (a *Atlas) frame(pitchIdx, yawIdx int) *Impostor {
	if yawIdx < 0 {
		yawIdx += len(a.Yaws)
	}
	if yawIdx >= len(a.Yaws) {
		yawIdx -= len(a.Yaws)
	}
	return a.Frames[pitchIdx*len(a.Yaws)+yawIdx]
}

type weightedFrame struct {
	im *Impostor
	w  float64
}

func (a *Atlas) brackets(yaw, pitch float64) []weightedFrame {
	yaw = math.Mod(yaw, 360)
	if yaw < 0 {
		yaw += 360
	}
	yi0, yi1, yt := 0, 0, 0.0
	for i := 0; i < len(a.Yaws); i++ {
		y1 := a.Yaws[i]
		y2 := 360.0
		if i+1 < len(a.Yaws) {
			y2 = a.Yaws[i+1]
		}
		if yaw >= y1 && yaw <= y2 {
			yi0, yi1 = i, (i+1)%len(a.Yaws)
			yt = (yaw - y1) / (y2 - y1)
			break
		}
	}
	if len(a.Pitches) == 1 {
		return []weightedFrame{{a.frame(0, yi0), 1 - yt}, {a.frame(0, yi1), yt}}
	}
	pitch = clamp(pitch, a.Pitches[0], a.Pitches[len(a.Pitches)-1])
	pi0, pi1, pt := 0, 0, 0.0
	for i := 0; i+1 < len(a.Pitches); i++ {
		if pitch >= a.Pitches[i] && pitch <= a.Pitches[i+1] {
			pi0, pi1 = i, i+1
			pt = (pitch - a.Pitches[i]) / (a.Pitches[i+1] - a.Pitches[i])
			break
		}
	}
	out := make([]weightedFrame, 0, 4)
	out = append(out,
		weightedFrame{a.frame(pi0, yi0), (1 - pt) * (1 - yt)},
		weightedFrame{a.frame(pi0, yi1), (1 - pt) * yt},
		weightedFrame{a.frame(pi1, yi0), pt * (1 - yt)},
		weightedFrame{a.frame(pi1, yi1), pt * yt},
	)
	return out
}

func (a *Atlas) Blend(yaw, pitch float64) *GBuffer {
	frames := a.brackets(yaw, pitch)
	gb := &GBuffer{
		Width:    a.Width,
		Height:   a.Height,
		Samples:  make([]Sample, a.Width*a.Height),
		Coverage: make([]float32, a.Width*a.Height),
	}
	for i := range gb.Coverage {
		var sdf, colorWeight float64
		var base Color
		var normal Vec3
		var rough, spec, metal, depth float64
		var material uint8
		for _, wf := range frames {
			cov := float64(wf.im.Coverage[i]) / 255
			sdf += wf.w * float64(wf.im.SDF[i])
			cw := wf.w * cov
			if cw <= 0 {
				continue
			}
			colorWeight += cw
			base = base.Add(wf.im.sampleAlbedo(i).Scale(cw))
			normal = normal.Add(wf.im.sampleNormal(i).Mul(cw))
			r, s, m := unpackMaterial(wf.im.Materials[i])
			rough += r * cw
			spec += s * cw
			metal += m * cw
			depth += wf.im.sampleDepth(i) * cw
			material = wf.im.Materials[i]
		}
		alpha := clamp(sdf+0.5, 0, 1)
		if colorWeight < 1e-6 {
			alpha = 0
		}
		if alpha <= 0 {
			continue
		}
		inv := 1 / colorWeight
		gb.Coverage[i] = float32(alpha)
		gb.Samples[i] = Sample{
			Base:      base.Scale(inv),
			Normal:    normal.Normalize(),
			Roughness: float32(rough * inv),
			Metallic:  float32(metal * inv),
			Specular:  float32(spec * inv),
			Depth:     float32(depth * inv),
			Material:  material,
		}
	}
	return gb
}

func (a *Atlas) RenderProxy(cam Camera, yaw, pitch float64, light Lighting) *ShadedImage {
	return ShadeGBuffer(a.WarpBlend(cam, yaw, pitch), cam, light)
}
