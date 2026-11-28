package main

import (
	"image"
	"image/color"
	"math"
)

type clipVertex struct {
	cam   Vec3
	world Vec3
	uv    Vec2
	norm  Vec3
	tint  Vec3
}

func clipVertexFrom(v vertex, cam Camera) clipVertex {
	return clipVertex{
		cam:   cam.toCamera(v.pos),
		world: v.pos,
		uv:    v.uv,
		norm:  v.norm,
		tint:  v.tint,
	}
}

func mixClip(a, b clipVertex, t float64) clipVertex {
	return clipVertex{
		cam:   a.cam.Lerp(b.cam, t),
		world: a.world.Lerp(b.world, t),
		uv:    Vec2{lerp(a.uv.X, b.uv.X, t), lerp(a.uv.Y, b.uv.Y, t)},
		norm:  a.norm.Lerp(b.norm, t),
		tint:  a.tint.Lerp(b.tint, t),
	}
}

func clipPolygon(poly []clipVertex, plane viewPlane) []clipVertex {
	if len(poly) == 0 {
		return nil
	}
	out := make([]clipVertex, 0, len(poly)+2)
	prev := poly[len(poly)-1]
	prevD := plane.distance(prev.cam)
	prevIn := prevD >= -1e-9
	for _, cur := range poly {
		curD := plane.distance(cur.cam)
		curIn := curD >= -1e-9
		if curIn != prevIn {
			t := prevD / (prevD - curD)
			out = append(out, mixClip(prev, cur, clamp(t, 0, 1)))
		}
		if curIn {
			out = append(out, cur)
		}
		prev, prevD, prevIn = cur, curD, curIn
	}
	return out
}

func (cam Camera) clipTriangle(tri triangle) []clipVertex {
	poly := []clipVertex{
		clipVertexFrom(tri.a, cam),
		clipVertexFrom(tri.b, cam),
		clipVertexFrom(tri.c, cam),
	}
	for _, plane := range cam.clipPlanes() {
		poly = clipPolygon(poly, plane)
		if len(poly) < 3 {
			return nil
		}
	}
	return poly
}

type screenVertex struct {
	x, y, z float64
	cv      clipVertex
}

func edge2D(ax, ay, bx, by, px, py float64) float64 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}

type fragment struct {
	p    Vec3
	uv   Vec2
	norm Vec3
	tint Vec3
	mat  material
}

type Renderer struct {
	width, height int
	ss            int
	rw, rh        int
	camera        Camera
	tris          []triangle
	color         []Vec3
	depth         []float64
}

func newRenderer(width, height, ss int, cam Camera, tris []triangle) *Renderer {
	if ss < 1 {
		ss = 1
	}
	rw, rh := width*ss, height*ss
	return &Renderer{
		width: width, height: height, ss: ss,
		rw: rw, rh: rh,
		camera: cam,
		tris:   tris,
		color:  make([]Vec3, rw*rh),
		depth:  make([]float64, rw*rh),
	}
}

func (r *Renderer) projectPolygon(poly []clipVertex) []screenVertex {
	out := make([]screenVertex, 0, len(poly))
	for _, cv := range poly {
		x, y, z, ok := r.camera.project(cv.world, r.rw, r.rh)
		if !ok {
			return nil
		}
		out = append(out, screenVertex{x: x, y: y, z: z, cv: cv})
	}
	return out
}

func (r *Renderer) drawPolygon(poly []clipVertex, mat material) {
	sv := r.projectPolygon(poly)
	if len(sv) < 3 {
		return
	}
	for i := 1; i < len(sv)-1; i++ {
		r.drawScreenTriangle(sv[0], sv[i], sv[i+1], mat)
	}
}

func (r *Renderer) drawScreenTriangle(a, b, c screenVertex, mat material) {
	area := edge2D(a.x, a.y, b.x, b.y, c.x, c.y)
	if math.Abs(area) < 1e-10 {
		return
	}
	invArea := 1 / area
	minX := maxInt(0, int(math.Floor(math.Min(a.x, math.Min(b.x, c.x)))))
	maxX := minInt(r.rw-1, int(math.Ceil(math.Max(a.x, math.Max(b.x, c.x)))))
	minY := maxInt(0, int(math.Floor(math.Min(a.y, math.Min(b.y, c.y)))))
	maxY := minInt(r.rh-1, int(math.Ceil(math.Max(a.y, math.Max(b.y, c.y)))))
	if minX > maxX || minY > maxY {
		return
	}

	iz0, iz1, iz2 := 1/a.z, 1/b.z, 1/c.z
	for py := minY; py <= maxY; py++ {
		sy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			sx := float64(px) + 0.5
			w0 := edge2D(b.x, b.y, c.x, c.y, sx, sy) * invArea
			w1 := edge2D(c.x, c.y, a.x, a.y, sx, sy) * invArea
			w2 := 1 - w0 - w1
			if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
				continue
			}
			q := w0*iz0 + w1*iz1 + w2*iz2
			if q <= 1e-12 {
				continue
			}
			z := 1 / q
			idx := py*r.rw + px
			if z >= r.depth[idx] {
				continue
			}

			p0, p1, p2 := w0*iz0/q, w1*iz1/q, w2*iz2/q
			frag := fragment{
				p:    a.cv.world.Mul(p0).Add(b.cv.world.Mul(p1)).Add(c.cv.world.Mul(p2)),
				uv:   Vec2{a.cv.uv.X*p0 + b.cv.uv.X*p1 + c.cv.uv.X*p2, a.cv.uv.Y*p0 + b.cv.uv.Y*p1 + c.cv.uv.Y*p2},
				norm: a.cv.norm.Mul(p0).Add(b.cv.norm.Mul(p1)).Add(c.cv.norm.Mul(p2)),
				tint: a.cv.tint.Mul(p0).Add(b.cv.tint.Mul(p1)).Add(c.cv.tint.Mul(p2)),
				mat:  mat,
			}
			if mat != matTerrain && frag.p.Y < terrainHeight(frag.p.X, frag.p.Z)+0.001 {
				continue
			}
			if cutoutAlpha(mat, frag.uv) <= 0.5 {
				continue
			}
			r.depth[idx] = z
			r.color[idx] = shade(vertex{uv: frag.uv, norm: frag.norm, tint: frag.tint, material: mat}, frag.p, r.camera.Pos)
		}
	}
}

func (r *Renderer) rasterize() *image.RGBA {
	for y := 0; y < r.rh; y++ {
		for x := 0; x < r.rw; x++ {
			dir := r.camera.rayDir(float64(x)+0.5, float64(y)+0.5, r.rw, r.rh)
			r.color[y*r.rw+x] = skyColor(dir)
			r.depth[y*r.rw+x] = math.Inf(1)
		}
	}
	for _, tri := range r.tris {
		poly := r.camera.clipTriangle(tri)
		if len(poly) >= 3 {
			r.drawPolygon(poly, tri.a.material)
		}
	}
	return r.resolve()
}

func toneMap(c Vec3) Vec3 {
	c = Vec3{math.Max(c.X, 0), math.Max(c.Y, 0), math.Max(c.Z, 0)}
	return Vec3{
		c.X / (1 + c.X),
		c.Y / (1 + c.Y),
		c.Z / (1 + c.Z),
	}
}

func toSRGB(v float64) uint8 {
	v = clamp(v, 0, 1)
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(clamp(v, 0, 1) * 255))
}

func (r *Renderer) resolve() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, r.width, r.height))
	inv := 1 / float64(r.ss*r.ss)
	for y := 0; y < r.height; y++ {
		for x := 0; x < r.width; x++ {
			var sum Vec3
			for oy := 0; oy < r.ss; oy++ {
				row := (y*r.ss + oy) * r.rw
				for ox := 0; ox < r.ss; ox++ {
					sum = sum.Add(r.color[row+x*r.ss+ox])
				}
			}
			c := toneMap(sum.Mul(inv))
			img.SetRGBA(x, y, color.RGBA{
				R: toSRGB(c.X),
				G: toSRGB(c.Y),
				B: toSRGB(c.Z),
				A: 255,
			})
		}
	}
	return img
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
