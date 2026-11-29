package main

import "math"

type Field struct {
	Dir   []Vec3 // unit direction in screen space (x right, y up)
	Angle []float64
	Edge  []bool
	H, W  int
}

func buildField(fb *Framebuffer, cam Camera) *Field {
	w, h := fb.W, fb.H
	f := &Field{
		W:     w,
		H:     h,
		Dir:   make([]Vec3, w*h),
		Angle: make([]float64, w*h),
		Edge:  make([]bool, w*h),
	}
	// A stable, slightly tilted up-vector keeps grass strokes distinct from
	// the roof's ridge-following strokes.
	grassBase := Vec3{0.12, 1, 0}.Normalize()

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			p := fb.Pix[i]
			if !p.Hit {
				continue
			}
			f.Edge[i] = isEdge(fb, x, y)

			if p.Mat == MatGrass {
				jitter := (hash3(p.Point.X, p.Point.Z, 7) - 0.5) * 0.35
				c, s := math.Cos(jitter), math.Sin(jitter)
				dir := Vec3{c*grassBase.X - s*grassBase.Y, s*grassBase.X + c*grassBase.Y, 0}
				f.Dir[i] = dir
				f.Angle[i] = math.Atan2(dir.Y, dir.X)
				continue
			}

			// Screen-space anchor: tangent of the projected normal contour.
			// Using (-ny, nx) guarantees a non-horizontal fallback even when
			// the surface faces straight up, so roofs never collapse into
			// generic horizontal dashes.
			nx, ny := p.ViewN.X, p.ViewN.Y
			anchor := Vec3{-ny, nx, 0}
			if anchor.Len2() < 1e-12 {
				anchor = Vec3{0, 1, 0}
			}
			anchor = anchor.Normalize()

			var tangent Vec3
			if p.Tangent.Len2() > 1e-10 {
				tangent = projectScreen(p.Tangent, cam)
				if tangent.Len2() < 1e-10 {
					tangent = anchor
				}
				tangent = tangent.Normalize()
			}

			// Iso-irradiance direction: perpendicular to the tone gradient,
			// evaluated only across the same object+face to avoid leaks.
			iso := isoDirection(fb, x, y)

			curved := p.Mat == MatFoliage
			var dir Vec3
			switch {
			case curved:
				dir = iso.Scale(0.65).Add(anchor.Scale(0.35))
			case tangent.Len2() > 0:
				dir = tangent.Scale(0.72).Add(anchor.Scale(0.18)).Add(iso.Scale(0.10))
			default:
				dir = anchor.Scale(0.75).Add(iso.Scale(0.25))
			}
			if dir.Len2() < 1e-12 {
				dir = anchor
			}
			dir = dir.Normalize()
			f.Dir[i] = dir
			f.Angle[i] = math.Atan2(dir.Y, dir.X)
		}
	}
	return f
}

func projectScreen(v Vec3, cam Camera) Vec3 {
	return Vec3{v.Dot(cam.Right), v.Dot(cam.Up), 0}
}

func isEdge(fb *Framebuffer, x, y int) bool {
	i := y*fb.W + x
	p := fb.Pix[i]
	neighbors := [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}}
	for _, q := range neighbors {
		nx, ny := q[0], q[1]
		if nx < 0 || ny < 0 || nx >= fb.W || ny >= fb.H {
			return true
		}
		n := fb.Pix[ny*fb.W+nx]
		if !n.Hit || n.Obj != p.Obj || n.Face != p.Face {
			return true
		}
	}
	return false
}

func isoDirection(fb *Framebuffer, x, y int) Vec3 {
	i := y*fb.W + x
	p := fb.Pix[i]
	gx, gy := 0.0, 0.0
	got := 0
	if x+1 < fb.W && x-1 >= 0 {
		a := fb.Pix[i+1]
		b := fb.Pix[i-1]
		if a.Hit && b.Hit && a.Obj == p.Obj && a.Face == p.Face && b.Obj == p.Obj && b.Face == p.Face {
			gx = a.Tone - b.Tone
			got++
		}
	}
	if y+1 < fb.H && y-1 >= 0 {
		a := fb.Pix[(y+1)*fb.W+x]
		b := fb.Pix[(y-1)*fb.W+x]
		if a.Hit && b.Hit && a.Obj == p.Obj && a.Face == p.Face && b.Obj == p.Obj && b.Face == p.Face {
			gy = b.Tone - a.Tone // screen y points up; buffer rows point down
			got++
		}
	}
	_ = got
	if gx*gx+gy*gy < 1e-8 {
		return Vec3{}
	}
	return Vec3{-gy, gx, 0}.Normalize()
}

// hash3 returns a deterministic pseudo-random value in [0,1).
func hash3(x, y, z float64) float64 {
	n := math.Sin(x*127.1+y*311.7+z*74.7) * 43758.5453123
	return n - math.Floor(n)
}
