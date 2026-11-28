package main

import "math"

type Camera struct {
	Origin, LookAt Vec3
	FovDeg         float64
}

// cameraPath returns the camera for a frame on a fixed orbit, so the whole
// path is a pure function of the frame index (fully reproducible).
func cameraPath(frame int) Camera {
	angle := 0.35 + float64(frame)*0.045
	radius := 4.6
	height := 1.9 + 0.1*math.Sin(float64(frame)*0.3)
	return Camera{
		Origin: V(radius*math.Sin(angle), height, radius*math.Cos(angle)),
		LookAt: V(0, 0.55, 0),
		FovDeg: 42,
	}
}

// Buffers is a small G-buffer used by the watercolor post-process.
type Buffers struct {
	W, H int
	Col  []Color
	Nrm  []Vec3
	Dep  []float64
	ID   []int
	Pos  []Vec3
}

var skyColor = C(0.86, 0.90, 0.95)

func Render(cam Camera, w, h int) *Buffers {
	b := &Buffers{
		W: w, H: h,
		Col: make([]Color, w*h),
		Nrm: make([]Vec3, w*h),
		Dep: make([]float64, w*h),
		ID:  make([]int, w*h),
		Pos: make([]Vec3, w*h),
	}
	fwd := cam.LookAt.Sub(cam.Origin).Norm()
	right := fwd.Cross(V(0, 1, 0)).Norm()
	up := right.Cross(fwd)
	scale := math.Tan(cam.FovDeg*math.Pi/360) * 2
	aspect := float64(w) / float64(h)

	// 2x2 supersampling with a fixed sub-pixel grid (no randomness).
	offsets := [4][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			acc := C(0, 0, 0)
			var hit Hit
			found := false
			for si, off := range offsets {
				ndcX := ((float64(x)+off[0])/float64(w) - 0.5) * scale * aspect
				ndcY := (0.5 - (float64(y)+off[1])/float64(h)) * scale
				rd := fwd.Add(right.Mul(ndcX)).Add(up.Mul(ndcY)).Norm()
				hh, ok := intersectScene(cam.Origin, rd)
				if ok {
					acc = acc.Add(shade(hh, rd))
					if si == 0 {
						hit, found = hh, true
					}
				} else {
					acc = acc.Add(skyColor)
				}
			}
			b.Col[idx] = acc.Mul(0.25)
			if found {
				b.Nrm[idx] = hit.N
				b.Dep[idx] = hit.T
				b.ID[idx] = hit.MatID + 1
				b.Pos[idx] = hit.P
			} else {
				b.Dep[idx] = math.Inf(1)
				b.ID[idx] = 0
			}
		}
	}
	return b
}
