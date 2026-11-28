package impostor

import (
	"math"
)

type Sample struct {
	Base      Color
	Normal    Vec3
	Roughness float32
	Metallic  float32
	Specular  float32
	Depth     float32
	Material  uint8
}

type GBuffer struct {
	Width, Height int
	Samples       []Sample
	Coverage      []float32
}

type rawSample struct {
	base      Color
	normal    Vec3
	roughness float32
	metallic  float32
	specular  float32
	depth     float32
	material  uint8
}

type rawBuffer struct {
	w, h    int
	samples []rawSample
	valid   []bool
}

type clipVertex struct {
	p Vec3
	n Vec3
}

func clipNearPlane(poly []clipVertex) []clipVertex {
	const near = 1e-4
	if len(poly) == 0 {
		return nil
	}
	out := make([]clipVertex, 0, len(poly)+1)
	prev := poly[len(poly)-1]
	prevIn := prev.p.Z >= near
	for _, cur := range poly {
		curIn := cur.p.Z >= near
		if curIn != prevIn {
			t := (near - prev.p.Z) / (cur.p.Z - prev.p.Z)
			out = append(out, clipVertex{
				p: prev.p.Lerp(cur.p, t),
				n: prev.n.Lerp(cur.n, t).Normalize(),
			})
		}
		if curIn {
			out = append(out, cur)
		}
		prev, prevIn = cur, curIn
	}
	return out
}

func rasterTriangle(raw *rawBuffer, cam Camera, tri Triangle) {
	views := []clipVertex{
		{p: cam.ToView(tri.A.P), n: tri.A.N},
		{p: cam.ToView(tri.B.P), n: tri.B.N},
		{p: cam.ToView(tri.C.P), n: tri.C.N},
	}
	poly := clipNearPlane(views)
	if len(poly) < 3 {
		return
	}
	for i := 1; i+1 < len(poly); i++ {
		rasterClipped(raw, cam, poly[0], poly[i], poly[i+1], tri.Mat)
	}
}

func rasterClipped(raw *rawBuffer, cam Camera, a, b, c clipVertex, mat Material) {
	ax, ay, az, okA := cam.ProjectView(a.p)
	bx, by, bz, okB := cam.ProjectView(b.p)
	cx, cy, cz, okC := cam.ProjectView(c.p)
	if !okA || !okB || !okC {
		return
	}
	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if math.Abs(area) < 1e-9 {
		return
	}
	minX := int(math.Floor(math.Min(ax, math.Min(bx, cx))))
	maxX := int(math.Ceil(math.Max(ax, math.Max(bx, cx))))
	minY := int(math.Floor(math.Min(ay, math.Min(by, cy))))
	maxY := int(math.Ceil(math.Max(ay, math.Max(by, cy))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= raw.w {
		maxX = raw.w - 1
	}
	if maxY >= raw.h {
		maxY = raw.h - 1
	}
	if minX > maxX || minY > maxY {
		return
	}
	invArea := 1 / area
	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			w0 := ((bx-px)*(cy-py) - (by-py)*(cx-px)) * invArea
			w1 := ((cx-px)*(ay-py) - (cy-py)*(ax-px)) * invArea
			w2 := 1 - w0 - w1
			if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
				continue
			}
			invZ := w0/az + w1/bz + w2/cz
			if invZ <= 0 {
				continue
			}
			z := 1 / invZ
			idx := y*raw.w + x
			if raw.valid[idx] && float32(z) >= raw.samples[idx].depth {
				continue
			}
			n := a.n.Mul(w0 / az).Add(b.n.Mul(w1 / bz)).Add(c.n.Mul(w2 / cz)).Mul(1 / invZ).Normalize()
			raw.samples[idx] = rawSample{
				base:      mat.Base,
				normal:    n,
				roughness: float32(mat.Roughness),
				metallic:  float32(mat.Metallic),
				specular:  float32(mat.Specular),
				depth:     float32(z),
				material:  mat.MaterialID,
			}
			raw.valid[idx] = true
		}
	}
}

func renderRaw(mesh *Mesh, cam Camera, ss int) *rawBuffer {
	w, h := cam.Width*ss, cam.Height*ss
	raw := &rawBuffer{
		w:       w,
		h:       h,
		samples: make([]rawSample, w*h),
		valid:   make([]bool, w*h),
	}
	hiCam := cam
	hiCam.Width, hiCam.Height = w, h
	for i := range mesh.Tris {
		rasterTriangle(raw, hiCam, mesh.Tris[i])
	}
	return raw
}

func RenderGBuffer(mesh *Mesh, cam Camera, supersample int) *GBuffer {
	if supersample < 1 {
		supersample = 1
	}
	raw := renderRaw(mesh, cam, supersample)
	gb := &GBuffer{
		Width:    cam.Width,
		Height:   cam.Height,
		Samples:  make([]Sample, cam.Width*cam.Height),
		Coverage: make([]float32, cam.Width*cam.Height),
	}
	denom := float32(supersample * supersample)
	for y := 0; y < cam.Height; y++ {
		for x := 0; x < cam.Width; x++ {
			var base Color
			var normal Vec3
			var rough, metal, spec, depth float64
			var material uint8
			count := 0
			for sy := 0; sy < supersample; sy++ {
				for sx := 0; sx < supersample; sx++ {
					idx := (y*supersample+sy)*raw.w + x*supersample + sx
					if !raw.valid[idx] {
						continue
					}
					s := raw.samples[idx]
					base = base.Add(s.base)
					normal = normal.Add(s.normal)
					rough += float64(s.roughness)
					metal += float64(s.metallic)
					spec += float64(s.specular)
					depth += float64(s.depth)
					material = s.material
					count++
				}
			}
			out := y*cam.Width + x
			gb.Coverage[out] = float32(count) / denom
			if count == 0 {
				continue
			}
			inv := 1 / float64(count)
			gb.Samples[out] = Sample{
				Base:      base.Scale(inv),
				Normal:    normal.Normalize(),
				Roughness: float32(rough * inv),
				Metallic:  float32(metal * inv),
				Specular:  float32(spec * inv),
				Depth:     float32(depth * inv),
				Material:  material,
			}
		}
	}
	return gb
}
