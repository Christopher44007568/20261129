package main

import (
	"image"
	"image/color"
	"math"
)

// Camera is a simple look-at camera. Orthographic renders use FoVY <= 0.
type Camera struct {
	Eye, Target, Up Vec3
	Width, Height   int
	FOVY            float64 // radians; zero/negative selects orthographic
	OrthoHeight     float64
	Near, Far       float64
}

type frame struct {
	width, height int
	buf           []RGB
	depth         []float64
	origin        Vec3
	axis          [3]Vec3 // right, up, forward
	fovy          float64
	orthoH        float64
	near, far     float64
	ortho         bool
}

// Framebuffer is a shaded image plus its z-buffer.
type Framebuffer struct {
	Img   *image.RGBA
	depth []float64
	f     *frame
}

func NewFramebuffer(cam Camera) *Framebuffer {
	fwd := cam.Target.sub(cam.Eye).normalized()
	right := fwd.cross(cam.Up).normalized()
	up := right.cross(fwd).normalized()
	f := &frame{
		width:  cam.Width,
		height: cam.Height,
		buf:    make([]RGB, cam.Width*cam.Height),
		depth:  make([]float64, cam.Width*cam.Height),
		origin: cam.Eye,
		axis:   [3]Vec3{right, up, fwd},
		fovy:   cam.FOVY,
		orthoH: cam.OrthoHeight,
		near:   cam.Near,
		far:    cam.Far,
		ortho:  cam.FOVY <= 0,
	}
	for i := range f.depth {
		f.depth[i] = math.Inf(1)
	}
	return &Framebuffer{
		Img:   image.NewRGBA(image.Rect(0, 0, cam.Width, cam.Height)),
		depth: f.depth,
		f:     f,
	}
}

// SkyFill paints a vertical gradient before geometry is drawn.
func (fb *Framebuffer) SkyFill(top, bottom RGB) {
	f := fb.f
	for y := 0; y < f.height; y++ {
		t := float64(y) / float64(f.height-1)
		c := top.mix(bottom, t)
		for x := 0; x < f.width; x++ {
			f.buf[y*f.width+x] = c
		}
	}
}

func (f *frame) project(p Vec3) (sx, sy, invW, camZ float64, ok bool) {
	rel := p.sub(f.origin)
	cx := rel.X*f.axis[0].X + rel.Y*f.axis[0].Y + rel.Z*f.axis[0].Z
	cy := rel.X*f.axis[1].X + rel.Y*f.axis[1].Y + rel.Z*f.axis[1].Z
	cz := rel.X*f.axis[2].X + rel.Y*f.axis[2].Y + rel.Z*f.axis[2].Z
	if cz < f.near || cz > f.far {
		return 0, 0, 0, cz, false
	}
	if f.ortho {
		scale := float64(f.height) / f.orthoH
		sx = float64(f.width)/2 + cx*scale
		sy = float64(f.height)/2 - cy*scale
		return sx, sy, 1, cz, true
	}
	scale := float64(f.height) / (2 * math.Tan(f.fovy/2))
	invW = 1 / cz
	sx = float64(f.width)/2 + (cx/cz)*scale
	sy = float64(f.height)/2 - (cy/cz)*scale
	return sx, sy, invW, cz, true
}

// lightDir is shared by every view so shading stays comparable across images.
var lightDir = Vec3{-0.45, 0.82, 0.35}.normalized()

func shade(v Vertex) RGB {
	n := v.Normal
	diff := math.Max(0, n.X*lightDir.X+n.Y*lightDir.Y+n.Z*lightDir.Z)
	k := 0.55 + 0.5*diff
	if v.Skirt {
		k *= 0.7
	}
	return RGB{
		clamp01(v.Col.R * k),
		clamp01(v.Col.G * k),
		clamp01(v.Col.B * k),
	}
}

type projVertex struct {
	sx, sy, invW, camZ float64
	col                RGB
}

// DrawClipmap rasterizes all mesh triangles with perspective-correct color.
func (fb *Framebuffer) DrawClipmap(cm *Clipmap) {
	f := fb.f
	projs := make([]projVertex, len(cm.Vertices))
	for i, v := range cm.Vertices {
		sx, sy, invW, cz, ok := f.project(v.Pos)
		if !ok {
			projs[i] = projVertex{invW: -1}
			continue
		}
		projs[i] = projVertex{sx, sy, invW, cz, shade(v)}
	}
	for _, tri := range cm.Triangles {
		pv := [3]projVertex{projs[tri.V[0]], projs[tri.V[1]], projs[tri.V[2]]}
		if pv[0].invW < 0 || pv[1].invW < 0 || pv[2].invW < 0 {
			continue
		}
		fb.fillTriangle(pv)
	}
}

func (fb *Framebuffer) fillTriangle(pv [3]projVertex) {
	f := fb.f
	minX := max(0, int(math.Floor(math.Min(math.Min(pv[0].sx, pv[1].sx), pv[2].sx))))
	maxX := min(f.width-1, int(math.Ceil(math.Max(math.Max(pv[0].sx, pv[1].sx), pv[2].sx))))
	minY := max(0, int(math.Floor(math.Min(math.Min(pv[0].sy, pv[1].sy), pv[2].sy))))
	maxY := min(f.height-1, int(math.Ceil(math.Max(math.Max(pv[0].sy, pv[1].sy), pv[2].sy))))

	den := edgeTri(pv[0], pv[1], pv[2])
	if math.Abs(den) < 1e-12 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			w0 := edge(pv[1], pv[2], px, py) / den
			w1 := edge(pv[2], pv[0], px, py) / den
			w2 := edge(pv[0], pv[1], px, py) / den
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			// Perspective-correct interpolation via 1/w weights.
			iw := w0*pv[0].invW + w1*pv[1].invW + w2*pv[2].invW
			z := (w0*pv[0].camZ*pv[0].invW + w1*pv[1].camZ*pv[1].invW +
				w2*pv[2].camZ*pv[2].invW) / iw
			idx := y*f.width + x
			if z >= f.depth[idx] {
				continue
			}
			r := (w0*pv[0].col.R*pv[0].invW + w1*pv[1].col.R*pv[1].invW +
				w2*pv[2].col.R*pv[2].invW) / iw
			g := (w0*pv[0].col.G*pv[0].invW + w1*pv[1].col.G*pv[1].invW +
				w2*pv[2].col.G*pv[2].invW) / iw
			b := (w0*pv[0].col.B*pv[0].invW + w1*pv[1].col.B*pv[1].invW +
				w2*pv[2].col.B*pv[2].invW) / iw
			f.depth[idx] = z
			f.buf[idx] = RGB{clamp01(r), clamp01(g), clamp01(b)}
		}
	}
}

func edge(a, b projVertex, x, y float64) float64 {
	return (b.sx-a.sx)*(y-a.sy) - (b.sy-a.sy)*(x-a.sx)
}

func edgeTri(a, b, c projVertex) float64 {
	return edge(a, b, c.sx, c.sy)
}

// DrawWorldLine projects and rasterizes a 3D line segment with depth test.
func (fb *Framebuffer) DrawWorldLine(a, b Vec3, col RGB, thickness int) {
	fb.drawWorldLine(a, b, col, thickness, true)
}

// DrawWorldLineOverlay ignores the z-buffer so annotations stay on top.
func (fb *Framebuffer) DrawWorldLineOverlay(a, b Vec3, col RGB, thickness int) {
	fb.drawWorldLine(a, b, col, thickness, false)
}

func (fb *Framebuffer) drawWorldLine(a, b Vec3, col RGB, thickness int, depthTest bool) {
	f := fb.f
	pa, ok1 := fb.projectPoint(a)
	pb, ok2 := fb.projectPoint(b)
	if !ok1 || !ok2 {
		return
	}
	dx := pb.sx - pa.sx
	dy := pb.sy - pa.sy
	steps := int(math.Max(math.Abs(dx), math.Abs(dy))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		wp := Vec3{
			a.X + (b.X-a.X)*t,
			a.Y + (b.Y-a.Y)*t,
			a.Z + (b.Z-a.Z)*t,
		}
		p, ok := fb.projectPoint(wp)
		if !ok {
			continue
		}
		x, y := int(math.Round(p.sx)), int(math.Round(p.sy))
		for oy := -thickness; oy <= thickness; oy++ {
			for ox := -thickness; ox <= thickness; ox++ {
				xx, yy := x+ox, y+oy
				if xx < 0 || yy < 0 || xx >= f.width || yy >= f.height {
					continue
				}
				idx := yy*f.width + xx
				if !depthTest || p.camZ <= f.depth[idx] {
					f.depth[idx] = p.camZ
					f.buf[idx] = col
				}
			}
		}
	}
}

type screenPoint struct {
	sx, sy, camZ float64
}

func (fb *Framebuffer) projectPoint(p Vec3) (screenPoint, bool) {
	sx, sy, _, cz, ok := fb.f.project(p)
	return screenPoint{sx, sy, cz}, ok
}

// Present converts the linear color buffer into an 8-bit RGBA image.
func (fb *Framebuffer) Present() *image.RGBA {
	f := fb.f
	for y := 0; y < f.height; y++ {
		for x := 0; x < f.width; x++ {
			c := f.buf[y*f.width+x]
			fb.Img.SetRGBA(x, y, rgba(c))
		}
	}
	return fb.Img
}

func toByte(v float64) uint8 {
	return uint8(math.Round(clamp01(v) * 255))
}

func rgba(c RGB) color.RGBA {
	return color.RGBA{R: toByte(c.R), G: toByte(c.G), B: toByte(c.B), A: 255}
}
