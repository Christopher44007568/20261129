package impostor

import "math"

type warpedFrame struct {
	width, height int
	samples       []Sample
	coverage      []uint8
	sdf           []float32
	zbuf          []float32
	valid         []bool
}

func warpImpostor(im *Impostor, srcCam, dstCam Camera) *warpedFrame {
	out := &warpedFrame{
		width:    dstCam.Width,
		height:   dstCam.Height,
		samples:  make([]Sample, dstCam.Width*dstCam.Height),
		coverage: make([]uint8, dstCam.Width*dstCam.Height),
		zbuf:     make([]float32, dstCam.Width*dstCam.Height),
		valid:    make([]bool, dstCam.Width*dstCam.Height),
	}
	accWeight := make([]float64, len(out.samples))
	accCoverage := make([]float64, len(out.samples))
	for i := range out.zbuf {
		out.zbuf[i] = float32(math.Inf(1))
	}
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			si := y*im.Width + x
			if im.Coverage[si] == 0 {
				continue
			}
			world := srcCam.WorldAtDepth(x, y, im.sampleDepth(si))
			v := dstCam.ToView(world)
			sx, sy, z, ok := dstCam.ProjectView(v)
			if !ok {
				continue
			}
			s := im.sample(si)
			s.Depth = float32(z)
			cov := float64(im.Coverage[si]) / 255
			x0 := int(math.Floor(sx - 0.5))
			y0 := int(math.Floor(sy - 0.5))
			ax := sx - 0.5 - float64(x0)
			ay := sy - 0.5 - float64(y0)
			weights := [4]float64{(1 - ax) * (1 - ay), ax * (1 - ay), (1 - ax) * ay, ax * ay}
			xs := [4]int{x0, x0 + 1, x0, x0 + 1}
			ys := [4]int{y0, y0, y0 + 1, y0 + 1}
			for k := 0; k < 4; k++ {
				tx, ty := xs[k], ys[k]
				if tx < 0 || ty < 0 || tx >= out.width || ty >= out.height || weights[k] <= 1e-8 {
					continue
				}
				di := ty*out.width + tx
				const zTolerance = 0.12
				switch {
				case !out.valid[di] || z < float64(out.zbuf[di])-zTolerance:
					out.samples[di] = s
					out.zbuf[di] = float32(z)
					accWeight[di] = weights[k]
					accCoverage[di] = weights[k] * cov
					out.valid[di] = true
				case math.Abs(z-float64(out.zbuf[di])) <= zTolerance:
					accWeight[di] += weights[k]
					accCoverage[di] += weights[k] * cov
					old := out.samples[di]
					inv := 1 / accWeight[di]
					prev := 1 - weights[k]*inv
					out.samples[di].Base = old.Base.Scale(prev).Add(s.Base.Scale(weights[k] * inv))
					out.samples[di].Normal = old.Normal.Mul(prev).Add(s.Normal.Mul(weights[k] * inv)).Normalize()
					out.samples[di].Roughness = float32(float64(old.Roughness)*prev + float64(s.Roughness)*weights[k]*inv)
					out.samples[di].Specular = float32(float64(old.Specular)*prev + float64(s.Specular)*weights[k]*inv)
					out.samples[di].Metallic = float32(float64(old.Metallic)*prev + float64(s.Metallic)*weights[k]*inv)
					out.samples[di].Depth = float32(float64(old.Depth)*prev + z*weights[k]*inv)
				}
			}
		}
	}
	for i := range out.coverage {
		if !out.valid[i] {
			continue
		}
		out.coverage[i] = uint8(clamp(accCoverage[i]*255+0.5, 1, 255))
	}
	fillWarpHoles(out, 2)
	out.sdf = computeSDF(out.coverage, out.width, out.height)
	return out
}

func fillWarpHoles(wf *warpedFrame, passes int) {
	dx := [8]int{-1, 0, 1, -1, 1, -1, 0, 1}
	dy := [8]int{-1, -1, -1, 0, 0, 1, 1, 1}
	for pass := 0; pass < passes; pass++ {
		changed := false
		for y := 1; y+1 < wf.height; y++ {
			for x := 1; x+1 < wf.width; x++ {
				i := y*wf.width + x
				if wf.valid[i] {
					continue
				}
				count := 0
				best := -1
				for k := range dx {
					ni := (y+dy[k])*wf.width + x + dx[k]
					if !wf.valid[ni] {
						continue
					}
					count++
					if best < 0 || wf.zbuf[ni] < wf.zbuf[best] {
						best = ni
					}
				}
				if count < 6 {
					continue
				}
				wf.samples[i] = wf.samples[best]
				wf.coverage[i] = wf.coverage[best]
				wf.zbuf[i] = wf.zbuf[best]
				wf.valid[i] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
}

func blendWarped(frames []weightedFrame, atlas *Atlas, cam Camera) *GBuffer {
	w, h := cam.Width, cam.Height
	gb := &GBuffer{
		Width:    w,
		Height:   h,
		Samples:  make([]Sample, w*h),
		Coverage: make([]float32, w*h),
	}
	warped := make([]*warpedFrame, 0, len(frames))
	weights := make([]float64, 0, len(frames))
	for _, wf := range frames {
		if wf.w <= 1e-8 {
			continue
		}
		srcCam := OrbitCamera(wf.im.Yaw, wf.im.Pitch, atlas.Distance, wf.im.Width, wf.im.Height)
		warped = append(warped, warpImpostor(wf.im, srcCam, cam))
		weights = append(weights, wf.w)
	}
	primary := 0
	for i := 1; i < len(weights); i++ {
		if weights[i] > weights[primary] {
			primary = i
		}
	}
	for i := 0; i < w*h; i++ {
		var sdf float64
		for j, wf := range warped {
			wt := weights[j]
			sdf += wt * float64(wf.sdf[i])
		}
		alpha := clamp(sdf+0.5, 0, 1)
		if alpha <= 0 {
			continue
		}
		source := primary
		if warped[source].coverage[i] == 0 {
			best := -1.0
			for j, wf := range warped {
				score := weights[j] * float64(wf.coverage[i])
				if score > best {
					best, source = score, j
				}
			}
		}
		if warped[source].coverage[i] == 0 {
			continue
		}
		s := warped[source].samples[i]
		gb.Coverage[i] = float32(alpha)
		gb.Samples[i] = s
	}
	return gb
}

func (a *Atlas) WarpBlend(cam Camera, yaw, pitch float64) *GBuffer {
	return blendWarped(a.brackets(yaw, pitch), a, cam)
}
