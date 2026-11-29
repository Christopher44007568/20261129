package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"
)

func (chain *MipChain) SampleRoughness(d Vec3, roughness float64) Vec3 {
	last := len(chain.Levels) - 1
	l := clamp(roughness, 0, 1) * float64(last)
	l0 := int(math.Floor(l))
	l1 := minInt(l0+1, last)
	t := l - float64(l0)
	c0 := chain.Levels[l0].Image.SampleDir(d)
	if l1 == l0 {
		return c0
	}
	c1 := chain.Levels[l1].Image.SampleDir(d)
	return c0.Lerp(c1, t)
}

func renderMipSheet(chain *MipChain) *image.RGBA {
	const (
		w     = 1648
		h     = 416
		m     = 16
		gap   = 12
		cols  = 5
		rows  = 2
		barH  = 5
		tileH = 156
	)
	cellW := (w - 2*m - (cols-1)*gap) / cols
	bg := color.RGBA{R: 8, G: 11, B: 17, A: 255}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(out, 0, 0, w, h, bg)

	for level := 0; level < len(chain.Levels) && level < cols*rows; level++ {
		col := level % cols
		row := level / cols
		x0 := m + col*(cellW+gap)
		y0 := m + row*(tileH+gap+barH)
		mip := chain.Levels[level]
		drawBilinear(out, mip.Image, x0, y0, cellW, tileH, 0.90)
		rough := mip.Roughness
		edge := color.RGBA{
			R: uint8(50 + 155*rough),
			G: uint8(155 - 60*rough),
			B: uint8(220 - 170*rough),
			A: 255,
		}
		drawBorder(out, x0, y0, cellW, tileH, edge)
		fillRect(out, x0, y0+tileH+4, x0+cellW, y0+tileH+4+barH, edge)
		fillRect(out, x0+7, y0+7, x0+154, y0+35, color.RGBA{R: 6, G: 9, B: 14, A: 255})
		drawText(out, x0+11, y0+10, 1, color.RGBA{R: 220, G: 232, B: 240, A: 255},
			fmt.Sprintf("L%d  %dX%d", level, mip.W, mip.H))
		drawText(out, x0+11, y0+21, 1, edge, fmt.Sprintf("R %.2f  ALPHA %.3f", mip.Roughness, mip.Alpha))
		for i := 0; i < 18; i++ {
			t := float64(i) / 17
			xx := x0 + int(t*float64(cellW-1))
			blendRGBA(out, xx, y0+tileH+4+2, color.RGBA{255, 255, 255, 255}, 0.18)
		}
	}
	return out
}

type SphereStyle struct {
	Size               int
	Roughness          float64
	F0                 Vec3
	Exposure           float64
	BackgroundExposure float64
	Vignette           float64
}

func intersectSphere(o, d Vec3, radius float64) (float64, bool) {
	b := o.Dot(d)
	c := o.Dot(o) - radius*radius
	disc := b*b - c
	if disc < 0 {
		return 0, false
	}
	t := -b - math.Sqrt(disc)
	if t <= 0 {
		return 0, false
	}
	return t, true
}

func skyBackground(chain *MipChain, d Vec3, exposure float64, vignette float64) Vec3 {
	c := chain.SampleRoughness(d, 0.025)
	horizon := math.Exp(-0.5 * math.Pow(d.Y/0.17, 2))
	c = c.Add(V3(0.010, 0.014, 0.021).Scale(horizon))
	c = c.Scale(exposure)
	if vignette > 0 {
		r2 := saturate((d.X*d.X + d.Y*d.Y) / 0.62)
		c = c.Scale(1 - vignette*r2*r2)
	}
	return c
}

func tracePixel(chain *MipChain, style SphereStyle, px, py float64) Vec3 {
	tanHalf := math.Tan(16 * math.Pi / 180)
	sx := (px/float64(style.Size))*2 - 1
	sy := 1 - (py/float64(style.Size))*2
	d := V3(sx*tanHalf, sy*tanHalf, -1).Normalize()
	o := V3(0, 0, 4.2)

	if t, ok := intersectSphere(o, d, 1); ok {
		hit := o.Add(d.Scale(t))
		n := hit.Normalize()
		v := d.Scale(-1)
		ndv := saturate(n.Dot(v))
		r := reflectDir(d, n).Normalize()
		env := chain.SampleRoughness(r, style.Roughness)
		fresnel := style.F0.Add(V3(1, 1, 1).Sub(style.F0).Scale(math.Pow(1-ndv, 5)))
		spec := env.Mul(fresnel)

		rim := math.Pow(1-ndv, 7)
		spec = spec.Add(env.Mul(style.F0).Scale(0.12 * rim))
		return spec
	}

	return skyBackground(chain, d, style.BackgroundExposure, style.Vignette)
}

func renderSphere(chain *MipChain, style SphereStyle) *image.RGBA {
	size := style.Size
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	workers := 12
	if workers > size {
		workers = size
	}
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range jobs {
				for x := 0; x < size; x++ {
					var c Vec3
					const aa = 3
					for sy := 0; sy < aa; sy++ {
						for sx := 0; sx < aa; sx++ {
							px := float64(x) + (float64(sx)+0.5)/aa
							py := float64(y) + (float64(sy)+0.5)/aa
							c = c.Add(tracePixel(chain, style, px, py))
						}
					}
					c = c.Scale(1.0 / (aa * aa))
					out.SetRGBA(x, y, colorFromLinear(c, style.Exposure))
				}
			}
		}()
	}
	for y := 0; y < size; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return out
}

func annotateSphere(im *image.RGBA, title, detail string, accent color.RGBA) {
	x0 := 24
	y0 := im.Bounds().Dy() - 52
	fillRect(im, x0, y0, x0+430, y0+38, color.RGBA{R: 6, G: 9, B: 14, A: 255})
	fillRect(im, x0, y0, x0+3, y0+38, accent)
	drawText(im, x0+12, y0+7, 1, color.RGBA{R: 225, G: 235, B: 242, A: 255}, title)
	drawText(im, x0+12, y0+21, 1, color.RGBA{R: 125, G: 146, B: 162, A: 255}, detail)
}
