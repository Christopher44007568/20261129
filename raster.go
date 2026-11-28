package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// LightDir points from the scene toward the sun.
var LightDir = Norm(V3{0.45, 0.8, -0.3})

// Renderer is a tiny software rasterizer with a depth buffer, an ordered
// translucent pass, and a coverage (transparency mask) buffer.
type Renderer struct {
	W, H  int
	Img   *image.RGBA
	Depth []float64
	Mask  []float64
	Cam   Camera

	opaque []Tri
	trans  []Tri
}

func NewRenderer(cam Camera, skyTop, skyBot [3]float64) *Renderer {
	w, h := cam.W, cam.H
	r := &Renderer{
		W: w, H: h, Cam: cam,
		Img:   image.NewRGBA(image.Rect(0, 0, w, h)),
		Depth: make([]float64, w*h),
		Mask:  make([]float64, w*h),
	}
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			i := y*w + x
			r.Depth[i] = math.Inf(1)
			c := [3]float64{
				skyTop[0]*(1-t) + skyBot[0]*t,
				skyTop[1]*(1-t) + skyBot[1]*t,
				skyTop[2]*(1-t) + skyBot[2]*t,
			}
			r.Img.SetRGBA(x, y, toRGBA(c))
		}
	}
	return r
}

func toRGBA(c [3]float64) color.RGBA {
	return color.RGBA{
		uint8(clamp(c[0], 0, 1)*255 + 0.5),
		uint8(clamp(c[1], 0, 1)*255 + 0.5),
		uint8(clamp(c[2], 0, 1)*255 + 0.5),
		255,
	}
}

// Add queues a triangle; textured or alpha<1 triangles go to the
// translucent pass, everything else to the opaque pass.
func (r *Renderer) Add(t Tri) {
	if t.Tex == nil && t.Alpha >= 1 {
		r.opaque = append(r.opaque, t)
	} else {
		r.trans = append(r.trans, t)
	}
}

func lambert(n V3) float64 {
	d := Dot(n, LightDir)
	if d < 0 {
		d = -d // two-sided: impostors and ground
	}
	return 0.35 + 0.65*d
}

// Render draws opaque triangles with depth writes, then translucent
// triangles back-to-front with alpha blending (depth test, no write).
func (r *Renderer) Render() {
	for _, t := range r.opaque {
		r.draw(t, false)
	}
	depths := make([]float64, len(r.trans))
	for i, t := range r.trans {
		depths[i] = (r.Cam.Depth(t.P[0]) + r.Cam.Depth(t.P[1]) + r.Cam.Depth(t.P[2])) / 3
	}
	idx := make([]int, len(r.trans))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return depths[idx[a]] > depths[idx[b]] })
	for _, i := range idx {
		r.draw(r.trans[i], true)
	}
}

const nearPlane = 0.1

type vtx struct {
	p  V3
	uv [2]float64
}

// clipNear clips a view-space polygon against the near plane, so geometry
// crossing the camera (ground plane, close trees) is kept instead of dropped.
func clipNear(poly []vtx) []vtx {
	var out []vtx
	for i := range poly {
		a := poly[i]
		b := poly[(i+1)%len(poly)]
		ain, bin := a.p.Z >= nearPlane, b.p.Z >= nearPlane
		if ain {
			out = append(out, a)
		}
		if ain != bin {
			t := (nearPlane - a.p.Z) / (b.p.Z - a.p.Z)
			out = append(out, vtx{
				p: Add(a.p, Scale(Sub(b.p, a.p), t)),
				uv: [2]float64{
					a.uv[0] + (b.uv[0]-a.uv[0])*t,
					a.uv[1] + (b.uv[1]-a.uv[1])*t,
				},
			})
		}
	}
	return out
}

func (r *Renderer) draw(t Tri, blend bool) {
	poly := make([]vtx, 3)
	for i := 0; i < 3; i++ {
		poly[i] = vtx{p: r.Cam.ToView(t.P[i]), uv: t.UV[i]}
	}
	poly = clipNear(poly)
	if len(poly) < 3 {
		return
	}
	shade := lambert(t.Normal())
	for i := 1; i+1 < len(poly); i++ {
		r.raster([3]vtx{poly[0], poly[i], poly[i+1]}, t, shade, blend)
	}
}

func (r *Renderer) raster(tri [3]vtx, t Tri, shade float64, blend bool) {
	var sx, sy, sz [3]float64
	var uv [3][2]float64
	for i := 0; i < 3; i++ {
		sx[i], sy[i] = r.Cam.ProjectView(tri[i].p)
		sz[i] = tri[i].p.Z
		uv[i] = tri[i].uv
	}
	minX := int(math.Floor(math.Min(sx[0], math.Min(sx[1], sx[2]))))
	maxX := int(math.Ceil(math.Max(sx[0], math.Max(sx[1], sx[2]))))
	minY := int(math.Floor(math.Min(sy[0], math.Min(sy[1], sy[2]))))
	maxY := int(math.Ceil(math.Max(sy[0], math.Max(sy[1], sy[2]))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= r.W {
		maxX = r.W - 1
	}
	if maxY >= r.H {
		maxY = r.H - 1
	}
	if minX > maxX || minY > maxY {
		return
	}

	edge := func(ax, ay, bx, by, px, py float64) float64 {
		return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
	}
	area := edge(sx[0], sy[0], sx[1], sy[1], sx[2], sy[2])
	if math.Abs(area) < 1e-9 {
		return
	}
	baseCol := [3]float64{t.Col[0] * shade, t.Col[1] * shade, t.Col[2] * shade}

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge(sx[1], sy[1], sx[2], sy[2], px, py) / area
			w1 := edge(sx[2], sy[2], sx[0], sy[0], px, py) / area
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			z := w0*sz[0] + w1*sz[1] + w2*sz[2]
			i := y*r.W + x
			if z >= r.Depth[i] {
				continue
			}
			col := baseCol
			alpha := t.Alpha
			if t.Tex != nil {
				u := w0*uv[0][0] + w1*uv[1][0] + w2*uv[2][0]
				v := w0*uv[0][1] + w1*uv[1][1] + w2*uv[2][1]
				ta := t.Tex.Alpha(u, v)
				if ta <= 0.004 {
					continue
				}
				cr, cg, cb := t.Tex.Color(u, v)
				col = [3]float64{cr * shade, cg * shade, cb * shade}
				alpha *= ta
			}
			if blend {
				off := r.Img.PixOffset(x, y)
				p := r.Img.Pix
				p[off+0] = uint8(clamp(alpha*col[0]*255+(1-alpha)*float64(p[off+0]), 0, 255) + 0.5)
				p[off+1] = uint8(clamp(alpha*col[1]*255+(1-alpha)*float64(p[off+1]), 0, 255) + 0.5)
				p[off+2] = uint8(clamp(alpha*col[2]*255+(1-alpha)*float64(p[off+2]), 0, 255) + 0.5)
				r.Mask[i] = r.Mask[i]*(1-alpha) + alpha
			} else {
				r.Depth[i] = z
				r.Img.SetRGBA(x, y, toRGBA([3]float64{
					clamp(col[0], 0, 1), clamp(col[1], 0, 1), clamp(col[2], 0, 1)}))
				r.Mask[i] = 1
			}
		}
	}
}

// MaskImage converts the coverage buffer to a grayscale image.
func (r *Renderer) MaskImage() *image.Gray {
	g := image.NewGray(image.Rect(0, 0, r.W, r.H))
	for i, m := range r.Mask {
		g.Pix[i] = uint8(clamp(m, 0, 1)*255 + 0.5)
	}
	return g
}
