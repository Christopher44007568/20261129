package main

import "math"

const (
	projectionGain    = 0.78
	projectionScatter = 0.055
	wallExposure      = 1.22
)

var wallAlbedo = vec(0.86, 0.78, 0.65)

func projectionEnergyCap() V3 {
	return wallAlbedo.Mul(projectionGain * (1 + projectionScatter) * wallExposure)
}

type projectionView struct {
	CX      float64
	BottomY float64
	SX      float64
	SY      float64
	Inner   Arch
}

func defaultProjection() projectionView {
	return projectionView{
		CX: 800, BottomY: 908, SX: 480, SY: 306,
		Inner: defaultWindowView().Inner,
	}
}

func (p projectionView) sourceUV(x, y float64) (float64, float64) {
	u := (x - p.CX) / p.SX
	v := p.Inner.Bottom + (p.BottomY-y)/p.SY
	u += 0.010 * math.Sin(v*2.3+0.72)
	v += 0.0045 * math.Sin(u*3.8-0.35)
	return u, v
}

func sampleWindow(layer *WindowLayer, view WindowView, u, v float64) (float64, float64, V3) {
	sx, sy := view.Screen(u, v)
	sx -= 0.5
	sy -= 0.5
	x0 := int(math.Floor(sx))
	y0 := int(math.Floor(sy))
	tx := sx - float64(x0)
	ty := sy - float64(y0)
	var open, lead float64
	var trans V3
	for yy := 0; yy < 2; yy++ {
		wy := ty
		if yy == 0 {
			wy = 1 - ty
		}
		for xx := 0; xx < 2; xx++ {
			wx := tx
			if xx == 0 {
				wx = 1 - tx
			}
			px := x0 + xx
			py := y0 + yy
			if px < 0 || px >= imageWidth || py < 0 || py >= imageHeight {
				continue
			}
			i := py*imageWidth + px
			w := wx * wy
			open += layer.Open[i] * w
			lead += layer.Lead[i] * w
			trans = trans.Add(layer.Transmit[i].Mul(w))
		}
	}
	return clamp01(open), clamp01(lead), trans
}

func buildProjection(scene *Scene) ([]V3, []float64) {
	raw := make([]V3, imageWidth*imageHeight)
	alpha := make([]float64, imageWidth*imageHeight)
	proj := defaultProjection()
	view := scene.View

	minX := int(proj.CX - proj.SX*proj.Inner.Half - 8)
	maxX := int(proj.CX + proj.SX*proj.Inner.Half + 8)
	minY := int(proj.BottomY - (proj.Inner.Apex-proj.Inner.Bottom)*proj.SY - 8)
	maxY := int(proj.BottomY + 12)
	for y := max(0, minY); y <= min(maxY, imageHeight-1); y++ {
		for x := max(0, minX); x <= min(maxX, imageWidth-1); x++ {
			var sum V3
			var coverage float64
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					u, v := proj.sourceUV(
						float64(x)+0.25+float64(sx)*0.5,
						float64(y)+0.25+float64(sy)*0.5,
					)
					if !proj.Inner.Contains(u, v) {
						continue
					}
					open, lead, trans := sampleWindow(scene.Layer, view, u, v)
					pass := open * (1 - lead)
					coverage += pass
					sum = sum.Add(trans.Mul(pass))
				}
			}
			i := y*imageWidth + x
			raw[i] = sum.Mul(0.25)
			alpha[i] = coverage * 0.25
		}
	}
	return raw, alpha
}

func boxBlurV3(src []V3, radius, passes int) []V3 {
	w, h := imageWidth, imageHeight
	a := append([]V3(nil), src...)
	b := make([]V3, len(src))
	for pass := 0; pass < passes; pass++ {
		for y := 0; y < h; y++ {
			row := y * w
			var sum V3
			for x := -radius; x <= radius; x++ {
				if x >= 0 && x < w {
					sum = sum.Add(a[row+x])
				}
			}
			for x := 0; x < w; x++ {
				b[row+x] = sum.Mul(1 / float64(2*radius+1))
				out := x - radius
				in := x + radius + 1
				if out >= 0 && out < w {
					sum = sum.Sub(a[row+out])
				}
				if in >= 0 && in < w {
					sum = sum.Add(a[row+in])
				}
			}
		}
		a, b = b, a
		for x := 0; x < w; x++ {
			var sum V3
			for y := -radius; y <= radius; y++ {
				if y >= 0 && y < h {
					sum = sum.Add(a[y*w+x])
				}
			}
			for y := 0; y < h; y++ {
				b[y*w+x] = sum.Mul(1 / float64(2*radius+1))
				out := y - radius
				in := y + radius + 1
				if out >= 0 && out < h {
					sum = sum.Sub(a[out*w+x])
				}
				if in >= 0 && in < h {
					sum = sum.Add(a[in*w+x])
				}
			}
		}
		a, b = b, a
	}
	return a
}

func renderWall(scene *Scene) *frame {
	raw, _ := buildProjection(scene)
	soft := boxBlurV3(raw, 1, 2)
	halo := boxBlurV3(raw, 18, 3)
	out := newFrame()

	for y := 0; y < imageHeight; y++ {
		fy := float64(y) + 0.5
		for x := 0; x < imageWidth; x++ {
			fx := float64(x) + 0.5
			i := y*imageWidth + x
			c := interiorSurface(fx, fy)

			// Projection light is attenuated before it reaches the wall. No
			// independent colour is generated here, so no channel can exceed
			// the transmitted window energy that produced it.
			projected := soft[i].MulV(wallAlbedo).Mul(projectionGain)
			texture := 0.90 + 0.10*valueNoise(fx*0.19, fy*0.17, 0x72a1)
			projected = projected.Mul(texture)
			scatter := halo[i].MulV(wallAlbedo).Mul(projectionGain * projectionScatter)
			c = c.Add(projected).Add(scatter)

			if y > 916 && y < 944 {
				c = c.Mul(0.88)
			}
			c = finishPixel(c, x, y, wallExposure)
			out.set(x, y, c)
		}
	}
	return out
}
