// Package render 是一个不依赖任何图形 SDK 的极简软件渲染器：
// 三角形光栅化、深度缓冲、Blinn-Phong 光照与抛光高光全部手写。
package render

import (
	"image"
	"image/color"
	"math"
)

// Vec3 是三维向量。
type Vec3 struct{ X, Y, Z float64 }

func Add(a, b Vec3) Vec3           { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func Sub(a, b Vec3) Vec3           { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func Scale(a Vec3, s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func Dot(a, b Vec3) float64        { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func Cross(a, b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func Norm(a Vec3) Vec3 {
	l := math.Sqrt(Dot(a, a))
	if l < 1e-12 {
		return Vec3{0, 0, 1}
	}
	return Vec3{a.X / l, a.Y / l, a.Z / l}
}

// Light 描述一个方向光。Dir 指向光源。
type Light struct {
	Dir       Vec3
	Color     [3]float64
	Intensity float64
}

// Shader 是每个像素调用的表面着色回调。
// worldPos 世界坐标；uv 表面参数坐标；n 几何外法线；t/b 为切向量，
// 用于把材料场的切空间凹凸法线变换到世界空间。
type Shader func(worldPos, n, t, b Vec3, u, v float64) [3]float64

// Camera 是简单的透视相机。
type Camera struct {
	Pos, Target, Up Vec3
	FovY            float64
}

type frame struct {
	origin, forward, right, up Vec3
	w, h, fovScale             float64
}

func (c Camera) frame(width, height int) frame {
	fwd := Norm(Sub(c.Target, c.Pos))
	right := Norm(Cross(fwd, c.Up))
	up := Cross(right, fwd)
	return frame{
		origin: c.Pos, forward: fwd, right: right, up: up,
		w: float64(width), h: float64(height),
		fovScale: math.Tan(c.FovY * 0.5),
	}
}

// project 把世界坐标变换为屏幕坐标 + 相机空间深度。
func (fr frame) project(p Vec3) (sx, sy, depth float64) {
	rel := Sub(p, fr.origin)
	depth = Dot(rel, fr.forward)
	ndcX := Dot(rel, fr.right) / (depth * fr.fovScale)
	ndcY := Dot(rel, fr.up) / (depth * fr.fovScale * (fr.w / fr.h))
	sx = (ndcX + 1) * 0.5 * fr.w
	sy = (1 - ndcY) * 0.5 * fr.h
	return sx, sy, depth
}

// Mesh 是带逐顶点参数坐标与切线基的三角形网格。
type Mesh struct {
	Pos                []Vec3
	Normal             []Vec3
	Tangent, Bitangent []Vec3
	U, V               []float64
	Index              []int
}

// Renderer 持有颜色缓冲与深度缓冲。
type Renderer struct {
	W, H  int
	color *image.RGBA
	depth []float64
	fr    frame
}

func New(width, height int, cam Camera) *Renderer {
	return &Renderer{
		W: width, H: height,
		color: image.NewRGBA(image.Rect(0, 0, width, height)),
		depth: make([]float64, width*height),
		fr:    cam.frame(width, height),
	}
}

// Clear 用背景色填充并重置深度缓冲。
func (r *Renderer) Clear(bg [3]float64) {
	for i := range r.depth {
		r.depth[i] = math.Inf(1)
	}
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			r.color.SetRGBA(x, y, color.RGBA{
				R: clamp8(bg[0]), G: clamp8(bg[1]), B: clamp8(bg[2]), A: 255,
			})
		}
	}
}

// Draw 用给定 shader 光栅化整个网格。
func (r *Renderer) Draw(m *Mesh, shader Shader) {
	for tri := 0; tri+2 < len(m.Index); tri += 3 {
		r.drawTri(m, m.Index[tri], m.Index[tri+1], m.Index[tri+2], shader)
	}
}

func (r *Renderer) drawTri(m *Mesh, i0, i1, i2 int, shader Shader) {
	p0, p1, p2 := m.Pos[i0], m.Pos[i1], m.Pos[i2]
	x0, y0, z0 := r.fr.project(p0)
	x1, y1, z1 := r.fr.project(p1)
	x2, y2, z2 := r.fr.project(p2)

	minX := maxInt(0, int(math.Floor(math.Min(x0, math.Min(x1, x2)))))
	maxX := minInt(r.W-1, int(math.Ceil(math.Max(x0, math.Max(x1, x2)))))
	minY := maxInt(0, int(math.Floor(math.Min(y0, math.Min(y1, y2)))))
	maxY := minInt(r.H-1, int(math.Ceil(math.Max(y0, math.Max(y1, y2)))))

	area := edge(x0, y0, x1, y1, x2, y2)
	if math.Abs(area) < 1e-9 {
		return
	}
	invArea := 1.0 / area
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			cx, cy := float64(px)+0.5, float64(py)+0.5
			w0 := edge(x1, y1, x2, y2, cx, cy) * invArea
			w1 := edge(x2, y2, x0, y0, cx, cy) * invArea
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			depth := w0*z0 + w1*z1 + w2*z2
			idx := py*r.W + px
			if depth >= r.depth[idx] {
				continue
			}
			r.depth[idx] = depth

			wp := Add(Add(Scale(p0, w0), Scale(p1, w1)), Scale(p2, w2))
			n := Norm(Add(Add(Scale(m.Normal[i0], w0), Scale(m.Normal[i1], w1)), Scale(m.Normal[i2], w2)))
			t := Norm(Add(Add(Scale(m.Tangent[i0], w0), Scale(m.Tangent[i1], w1)), Scale(m.Tangent[i2], w2)))
			bt := Norm(Add(Add(Scale(m.Bitangent[i0], w0), Scale(m.Bitangent[i1], w1)), Scale(m.Bitangent[i2], w2)))
			u := w0*m.U[i0] + w1*m.U[i1] + w2*m.U[i2]
			v := w0*m.V[i0] + w1*m.V[i1] + w2*m.V[i2]
			col := shader(wp, n, t, bt, u, v)
			col = Tone(col)
			r.color.SetRGBA(px, py, color.RGBA{
				R: clamp8(col[0]), G: clamp8(col[1]), B: clamp8(col[2]), A: 255,
			})
		}
	}
}

func edge(ax, ay, bx, by, cx, cy float64) float64 {
	return (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
}

// Image 暴露底层图像用于编码 PNG。
func (r *Renderer) Image() *image.RGBA { return r.color }

func clamp8(x float64) uint8 {
	x = math.Max(0, math.Min(1, x))
	return uint8(x*255 + 0.5)
}

// Tone 对线性着色结果做软高光压缩与 sRGB 伽马编码，让抛光面的白色
// 更接近照片观感，而不是线性数值下发灰的中间调。
func Tone(c [3]float64) [3]float64 {
	// 先按最大通道整体缩放，保持 RGB 比例，避免逐通道截断产生色边。
	maxC := math.Max(c[0], math.Max(c[1], c[2]))
	if maxC > 1.0 {
		s := 1.0 / maxC
		for i := range c {
			c[i] *= s
		}
	}
	out := [3]float64{}
	for i := 0; i < 3; i++ {
		out[i] = math.Pow(math.Max(0, c[i]), 1.0/2.2)
	}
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

// Lit 执行带环境光、漫反射与抛光高光的 Blinn-Phong 着色。
func Lit(n, view Vec3, baseColor [3]float64, shininess float64, lights []Light) [3]float64 {
	ambient := [3]float64{0.55 * baseColor[0], 0.55 * baseColor[1], 0.57 * baseColor[2]}
	col := ambient
	for _, l := range lights {
		lDir := Norm(l.Dir)
		diff := math.Max(0, Dot(n, lDir))
		half := Norm(Add(lDir, view))
		spec := 0.45 * math.Pow(math.Max(0, Dot(n, half)), shininess)
		k := l.Intensity
		col[0] += k * (baseColor[0]*diff*l.Color[0] + spec*l.Color[0])
		col[1] += k * (baseColor[1]*diff*l.Color[1] + spec*l.Color[1])
		col[2] += k * (baseColor[2]*diff*l.Color[2] + spec*l.Color[2])
	}
	return col
}
