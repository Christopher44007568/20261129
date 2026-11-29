package wood

import (
	"image"
	"math"
	"runtime"
	"sync"
)

type View struct {
	Name        string
	Description string
	Position    Vec3
	Target      Vec3
	VerticalFOV float64
}

func DefaultViews() []View {
	return []View{
		{
			Name:        "transverse",
			Description: "端面：垂直于树干轴线的横切面",
			Position:    V(0.27, 0.20, 1.58),
			Target:      V(0.01, 0.015, 0.015),
			VerticalFOV: 36,
		},
		{
			Name:        "tangential",
			Description: "弦切面：平行于树干轴线的偏心侧面",
			Position:    V(1.82, 0.20, 0.27),
			Target:      V(0.52, -0.01, 0.0),
			VerticalFOV: 36,
		},
		{
			Name:        "oblique",
			Description: "斜切面：与轴线和半径均斜交",
			Position:    V(1.40, 0.31, 1.39),
			Target:      V(0.18, 0.02, 0.11),
			VerticalFOV: 36,
		},
	}
}

type Camera struct {
	Position Vec3
	Forward  Vec3
	Right    Vec3
	Up       Vec3
	Aspect   float64
	HalfFOV  float64
}

func NewCamera(view View, aspect float64) Camera {
	worldUp := V(0, 1, 0)
	position := view.Position
	center := view.Target
	// Keep a well-conditioned screen basis for every requested view.
	right := worldUp.Cross(center.Sub(position)).Normalize()
	if right.Len() < 1e-8 {
		right = V(1, 0, 0)
	}
	up := center.Sub(position).Normalize().Cross(right).Normalize()
	return Camera{
		Position: position,
		Forward:  center.Sub(position).Normalize(),
		Right:    right,
		Up:       up,
		Aspect:   aspect,
		HalfFOV:  math.Tan(view.VerticalFOV * math.Pi / 360),
	}
}

func (c Camera) Ray(nx, ny float64) (Vec3, Vec3) {
	px := (2*nx - 1) * c.Aspect * c.HalfFOV
	py := (1 - 2*ny) * c.HalfFOV
	dir := c.Forward.Add(c.Right.Mul(px)).Add(c.Up.Mul(py)).Normalize()
	return c.Position, dir
}

type RenderOptions struct {
	Width       int
	Height      int
	Supersample int
}

// RenderSpecimen ray-casts the convex specimen. A pixel may cross more than one
// face at a corner; supersampling averages those samples, and every sample uses
// the identical world-space field at the exact intersection point.
func RenderSpecimen(f *Field, spec *Specimen, view View, opts RenderOptions) *image.RGBA {
	if opts.Width <= 0 {
		opts.Width = 1200
	}
	if opts.Height <= 0 {
		opts.Height = 900
	}
	if opts.Supersample <= 0 {
		opts.Supersample = 2
	}
	aspect := float64(opts.Width) / float64(opts.Height)
	cam := NewCamera(view, aspect)
	out := image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height))
	workers := runtime.GOMAXPROCS(0)
	if workers > opts.Height {
		workers = opts.Height
	}
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		y0 := worker * opts.Height / workers
		y1 := (worker + 1) * opts.Height / workers
		wg.Add(1)
		go func(top, bottom int) {
			defer wg.Done()
			renderRows(f, spec, cam, out, opts, top, bottom)
		}(y0, y1)
	}
	wg.Wait()
	return out
}

func renderRows(f *Field, spec *Specimen, cam Camera, out *image.RGBA, opts RenderOptions, y0, y1 int) {
	ss := opts.Supersample
	weight := 1 / float64(ss*ss)
	for y := y0; y < y1; y++ {
		for x := 0; x < opts.Width; x++ {
			var color Vec3
			for sy := 0; sy < ss; sy++ {
				ny := (float64(y) + (float64(sy)+0.5)/float64(ss)) / float64(opts.Height)
				for sx := 0; sx < ss; sx++ {
					nx := (float64(x) + (float64(sx)+0.5)/float64(ss)) / float64(opts.Width)
					origin, dir := cam.Ray(nx, ny)
					hit, ok := spec.Intersect(origin, dir)
					if ok {
						color = color.Add(shadePoint(f, spec, hit, dir.Mul(-1)))
					} else {
						color = color.Add(backgroundColor(nx, ny, cam.Aspect))
					}
				}
			}
			r, g, b := toneMap(color.Mul(weight))
			i := y*out.Stride + x*4
			out.Pix[i+0] = r
			out.Pix[i+1] = g
			out.Pix[i+2] = b
			out.Pix[i+3] = 255
		}
	}
}
