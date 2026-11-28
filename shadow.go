package main

import "math"

type ShadowRig struct {
	Center  Vec3
	Forward Vec3
	Right   Vec3
	Up      Vec3
	HalfW   float64
	HalfH   float64
	W       int
	H       int
	Depth   []float64
}

func newShadowRig(w, h int) *ShadowRig {
	center := Vec3{0, 3.0, 33.0}
	light := lightDir.Norm()
	right := light.Mul(-1).Cross(Vec3{0, 1, 0}).Norm()
	if right.Len() < 1e-8 {
		right = Vec3{1, 0, 0}
	}
	up := right.Cross(light.Mul(-1)).Norm()
	depth := make([]float64, w*h)
	for i := range depth {
		depth[i] = math.Inf(1)
	}
	return &ShadowRig{
		Center: center, Forward: light.Mul(-1), Right: right, Up: up,
		HalfW: 57.0, HalfH: 66.0, W: w, H: h, Depth: depth,
	}
}

func fitShadowRig(w, h int, batches ...[]CasterBatch) *ShadowRig {
	rig := newShadowRig(w, h)
	minU, maxU := 1e30, -1e30
	minV, maxV := 1e30, -1e30
	any := false
	for _, group := range batches {
		for _, batch := range group {
			for _, tri := range batch.Tris {
				for _, v := range tri.V {
					d := v.Pos.Sub(rig.Center)
					u := d.Dot(rig.Right)
					vv := d.Dot(rig.Up)
					minU, maxU = math.Min(minU, u), math.Max(maxU, u)
					minV, maxV = math.Min(minV, vv), math.Max(maxV, vv)
					any = true
				}
			}
		}
	}
	if !any {
		return rig
	}
	midU, midV := (minU+maxU)*0.5, (minV+maxV)*0.5
	rig.Center = rig.Center.Add(rig.Right.Mul(midU)).Add(rig.Up.Mul(midV))
	spanU, spanV := maxU-minU, maxV-minV
	padU := math.Max(5.5, spanU*0.10)
	padV := math.Max(5.5, spanV*0.10)
	rig.HalfW = spanU*0.5 + padU
	rig.HalfH = spanV*0.5 + padV
	return rig
}

func cloneShadowRig(src *ShadowRig) *ShadowRig {
	depth := make([]float64, src.W*src.H)
	for i := range depth {
		depth[i] = math.Inf(1)
	}
	cp := *src
	cp.Depth = depth
	return &cp
}

func (r *ShadowRig) project(p Vec3) (float64, float64, float64) {
	d := p.Sub(r.Center)
	u := d.Dot(r.Right)
	v := d.Dot(r.Up)
	z := d.Dot(r.Forward)
	sx := (u + r.HalfW) / (2 * r.HalfW) * float64(r.W)
	sy := (1 - (v+r.HalfH)/(2*r.HalfH)) * float64(r.H)
	return sx, sy, z
}

func (r *ShadowRig) depthAt(x, y int) float64 {
	if x < 0 || y < 0 || x >= r.W || y >= r.H {
		return math.Inf(1)
	}
	return r.Depth[y*r.W+x]
}

func (r *ShadowRig) Visibility(receiver Vec3, bias float64) float64 {
	sx, sy, rz := r.project(receiver)
	px := int(math.Floor(sx))
	py := int(math.Floor(sy))
	if px < 1 || py < 1 || px >= r.W-1 || py >= r.H-1 {
		return 1
	}
	lit := 0.0
	weight := 0.0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			d := r.depthAt(px+dx, py+dy)
			w := 1.0
			if dx != 0 {
				w *= 0.55
			}
			if dy != 0 {
				w *= 0.55
			}
			weight += w
			if math.IsInf(d, 1) || d+bias >= rz {
				lit += w
			}
		}
	}
	return lit / weight
}

func (r *ShadowRig) receiverPoint(p, normal Vec3, lift float64) Vec3 {
	return p.Add(normal.Norm().Mul(lift))
}
