package main

import (
	"math"
	"sync"
)

// Feat carries per-pixel reflection diagnostics for feature maps.
type Feat struct {
	WA, WB     float64 // normalized probe weights
	WEnv       float64 // environment fallback weight
	Correction float64 // weighted normal-correction factor
	Boundary   float64 // strongest boundary weight among probes
	RejectA    bool    // probe A rejected (through-wall visibility)
	RejectB    bool    // probe B rejected
	Reflective bool    // pixel used the reflection path
}

// Renderer shades the scene with probe-based reflections.
type Renderer struct {
	sc     *Scene
	probes []*Probe
}

// shadeRay is the capture-time path: reflections hit the env map only.
func shadeRay(sc *Scene, r Ray, depth int) Vec3 {
	return shade(sc, nil, r, depth, nil)
}

func (rn *Renderer) shade(r Ray, feat *Feat) Vec3 {
	return shade(rn.sc, rn.probes, r, 0, feat)
}

func shade(sc *Scene, probes []*Probe, r Ray, depth int, feat *Feat) Vec3 {
	h, ok := sc.Intersect(r, 1e9)
	if !ok {
		return envMap(r.Dir)
	}
	m := h.Mat
	col := m.Emit
	// Direct lighting with hard shadows.
	for _, l := range sc.Lights {
		toL := l.Pos.Sub(h.P)
		dist := toL.Len()
		ldir := toL.Scale(1 / dist)
		ndl := h.N.Dot(ldir)
		if ndl <= 0 {
			continue
		}
		if sc.Occluded(h.P.Add(h.N.Scale(1e-3)), l.Pos) {
			continue
		}
		col = col.Add(h.Albedo.Mul(l.Color).Scale(ndl / (dist * dist)))
	}
	col = col.Add(h.Albedo.Mul(sc.Amb))

	// Reflection: probes with env fallback, env-only inside captures.
	if m.Reflect > 0.02 {
		rdir := Reflect(r.Dir, h.N).Norm()
		origin := h.P.Add(h.N.Scale(1e-3))
		var rcol Vec3
		if probes == nil || depth > 0 {
			rcol = envMap(rdir)
		} else {
			var f Feat
			rcol, f = resolveReflection(sc, probes, origin, h.N, rdir)
			f.Reflective = true
			if feat != nil {
				*feat = f
			}
		}
		k := m.Reflect
		col = col.Scale(1 - k).Add(rcol.Scale(k))
	}
	return col
}

// resolveReflection blends up to two local probes with per-eye weights,
// normal correction, boundary falloff and environment fallback. Probes
// whose view of the shading point is blocked (through-wall pixels) are
// rejected outright instead of being blended in.
func resolveReflection(sc *Scene, probes []*Probe, pt, n, rdir Vec3) (Vec3, Feat) {
	var f Feat
	w := [2]float64{}
	c := [2]Vec3{}
	corr := [2]float64{}
	// Junction weighting: each probe owns the half-space around it; a
	// soft band across the midpoint blends the two so the junction
	// never shows distance-only double reflections.
	axis := probes[1].Pos.Sub(probes[0].Pos)
	ab := axis.Len()
	axis = axis.Scale(1 / ab)
	u := pt.Sub(probes[0].Pos).Dot(axis) / ab // 0 at probe A, 1 at probe B
	const band = 0.3
	junction := [2]float64{
		smoothstep(0.5+band, 0.5-band, u),
		smoothstep(0.5-band, 0.5+band, u),
	}
	for i, p := range probes {
		bw := p.boundaryWeight(pt)
		bw *= junction[i]
		if bw <= 0 {
			continue
		}
		if bw > f.Boundary {
			f.Boundary = bw
		}
		// Visibility: the probe must see the shading point, otherwise
		// its cubemap would contribute through-wall pixels.
		if sc.Occluded(p.Pos, pt) {
			if i == 0 {
				f.RejectA = true
			} else {
				f.RejectB = true
			}
			continue
		}
		dir, ok := p.parallaxDir(pt, rdir)
		if !ok {
			continue
		}
		// Normal correction: fade reflections at grazing angles where
		// parallax error dominates and leaks become visible.
		cf := math.Pow(saturate(n.Dot(rdir)), 0.5)
		corr[i] = cf
		w[i] = bw * cf
		c[i] = p.sampleDir(dir)
	}
	total := w[0] + w[1]
	if total > 1 {
		w[0] /= total
		w[1] /= total
		total = 1
	}
	f.WA, f.WB = w[0], w[1]
	f.WEnv = 1 - total
	if total > eps {
		f.Correction = (w[0]*corr[0] + w[1]*corr[1]) / total
	}
	col := c[0].Scale(w[0]).Add(c[1].Scale(w[1]))
	if f.WEnv > 0 {
		col = col.Add(envMap(rdir).Scale(f.WEnv))
	}
	return col, f
}

// Camera is a pinhole camera.
type Camera struct {
	Pos, Fwd, Right, Up Vec3
	TanHalf             float64
	Aspect              float64
}

// NewCamera builds a camera looking from pos toward look.
func NewCamera(pos, look Vec3, fovYDeg, aspect float64) Camera {
	fwd := look.Sub(pos).Norm()
	right := fwd.Cross(V(0, 1, 0)).Norm()
	up := right.Cross(fwd).Norm()
	return Camera{
		Pos: pos, Fwd: fwd, Right: right, Up: up,
		TanHalf: math.Tan(fovYDeg * math.Pi / 360),
		Aspect:  aspect,
	}
}

// Ray returns the primary ray through normalized pixel coords in [-1,1].
func (c Camera) Ray(nx, ny float64) Ray {
	d := c.Fwd.
		Add(c.Right.Scale(nx * c.TanHalf * c.Aspect)).
		Add(c.Up.Scale(ny * c.TanHalf))
	return Ray{c.Pos, d.Norm()}
}

// ringCam places a camera on the circular path at angleDeg, looking
// tangentially along the gallery; eye shifts it sideways for stereo.
func ringCam(angleDeg, eye float64, aspect float64) Camera {
	a := angleDeg * math.Pi / 180
	pos := V(pathRadius*math.Cos(a), eyeHeight, pathRadius*math.Sin(a))
	tan := V(-math.Sin(a), 0, math.Cos(a))
	inward := V(-math.Cos(a), 0, -math.Sin(a))
	fwd := tan.Add(inward.Scale(0.22)).Add(V(0, -0.06, 0)).Norm()
	right := fwd.Cross(V(0, 1, 0)).Norm()
	pos = pos.Add(right.Scale(eye))
	look := pos.Add(fwd)
	return NewCamera(pos, look, 62, aspect)
}

// renderEye renders one eye image and per-pixel features in parallel.
func renderEye(rn *Renderer, cam Camera, w, h int, feats []Feat) []Vec3 {
	buf := make([]Vec3, w*h)
	var wg sync.WaitGroup
	for y := 0; y < h; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			for x := 0; x < w; x++ {
				nx := 2*(float64(x)+0.5)/float64(w) - 1
				ny := 1 - 2*(float64(y)+0.5)/float64(h)
				ray := cam.Ray(nx, ny)
				var f Feat
				col := rn.shade(ray, &f)
				idx := y*w + x
				buf[idx] = col
				if feats != nil {
					feats[idx] = f
				}
			}
		}(y)
	}
	wg.Wait()
	return buf
}
