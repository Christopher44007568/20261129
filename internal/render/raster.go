package render

import (
	"image"
	"image/color"
	"math"

	"vcolorcheck/internal/colorspace"
)

// LinearRGBA is a fragment color in scene-linear space plus straight alpha.
type LinearRGBA struct {
	R, G, B, A float64
}

// Framebuffer is an RGBA8 target with a depth buffer and checker backdrop.
type Framebuffer struct {
	img   *image.NRGBA
	depth []float64
	w, h  int
}

const (
	ambient      = 0.25
	diffuse      = 0.75
	checkerSqPx  = 24
	checkerLight = 0.85
	checkerDark  = 0.72
)

// NewFramebuffer allocates an image already filled with the checkerboard.
func NewFramebuffer(w, h int) *Framebuffer {
	fb := &Framebuffer{
		img:   image.NewNRGBA(image.Rect(0, 0, w, h)),
		depth: make([]float64, w*h),
		w:     w,
		h:     h,
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fb.img.SetNRGBA(x, y, checkerColor(x, y))
			fb.depth[y*w+x] = math.Inf(1)
		}
	}
	return fb
}

// Image exposes the rendered pixels for PNG encoding.
func (fb *Framebuffer) Image() *image.NRGBA { return fb.img }

func checkerColor(x, y int) color.NRGBA {
	light := ((x / checkerSqPx) + (y / checkerSqPx)) % 2
	v := uint8(math.Round(checkerLight * 255))
	if light != 0 {
		v = uint8(math.Round(checkerDark * 255))
	}
	return color.NRGBA{R: v, G: v, B: v, A: 255}
}

// litVertex evaluates Lambert shading for one vertex in linear space.
func litVertex(lin [3]float64, normal [3]float64) LinearRGBA {
	lightDir := normalize3([3]float64{-0.4, -0.55, 0.73})
	d := normal[0]*lightDir[0] + normal[1]*lightDir[1] + normal[2]*lightDir[2]
	if d < 0 {
		d = 0
	}
	shade := ambient + diffuse*d
	return LinearRGBA{
		R: lin[0] * shade,
		G: lin[1] * shade,
		B: lin[2] * shade,
		A: 1,
	}
}

type screenVert struct {
	sx, sy, depth float64
	col           LinearRGBA
}

// RasterizeTriangle fills one triangle with Gouraud interpolation and
// per-pixel depth testing; transparent fragments are source-over blended
// over whatever is already in the target.
func (fb *Framebuffer) RasterizeTriangle(a, b, c screenVert) {
	minX := maxInt(0, int(math.Floor(min3(a.sx, b.sx, c.sx))))
	maxX := minInt(fb.w-1, int(math.Ceil(max3(a.sx, b.sx, c.sx))))
	minY := maxInt(0, int(math.Floor(min3(a.sy, b.sy, c.sy))))
	maxY := minInt(fb.h-1, int(math.Ceil(max3(a.sy, b.sy, c.sy))))
	denom := edgePoint(a, b, c.sx, c.sy)
	if math.Abs(denom) < 1e-12 {
		return
	}
	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			w0 := edgePoint(b, c, px, py) / denom
			w1 := edgePoint(c, a, px, py) / denom
			w2 := edgePoint(a, b, px, py) / denom
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			depth := w0*a.depth + w1*b.depth + w2*c.depth
			idx := y*fb.w + x
			if depth >= fb.depth[idx] {
				continue
			}
			col := LinearRGBA{
				R: w0*a.col.R + w1*b.col.R + w2*c.col.R,
				G: w0*a.col.G + w1*b.col.G + w2*c.col.G,
				B: w0*a.col.B + w1*b.col.B + w2*c.col.B,
				A: w0*a.col.A + w1*b.col.A + w2*c.col.A,
			}
			fb.depth[idx] = depth
			fb.blendPixel(idx, col)
		}
	}
}

// blendPixel composites a straight-alpha linear fragment over the target,
// encoding the final result to sRGB 8-bit.
func (fb *Framebuffer) blendPixel(idx int, frag LinearRGBA) {
	alpha := clamp(frag.A)
	base := fb.img.Pix[idx*4 : idx*4+4 : idx*4+4]
	bgLin := [3]float64{
		colorspace.DecodeToLinear(float64(base[0])/255, colorspace.SRGB),
		colorspace.DecodeToLinear(float64(base[1])/255, colorspace.SRGB),
		colorspace.DecodeToLinear(float64(base[2])/255, colorspace.SRGB),
	}
	out := [3]float64{frag.R, frag.G, frag.B}
	for c := 0; c < 3; c++ {
		mixed := alpha*clamp(out[c]) + (1-alpha)*bgLin[c]
		base[c] = to8(colorspace.EncodeFromLinear(mixed, colorspace.SRGB))
	}
	base[3] = 255
}

func edge(a, b screenVert, p [2]float64) float64 {
	return (b.sx-a.sx)*(p[1]-a.sy) - (b.sy-a.sy)*(p[0]-a.sx)
}

func edgePoint(a, b screenVert, px, py float64) float64 {
	return edge(a, b, [2]float64{px, py})
}

func clamp(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Min(1, math.Max(0, v))
}

func to8(v float64) uint8 { return uint8(math.Round(clamp(v) * 255)) }

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }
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
