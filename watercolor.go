package main

import "math"

// Watercolor stylization pipeline. All randomness comes from fixed hash
// noise fields (world-anchored pigment noise, screen-anchored paper grain),
// so frames on a camera path are temporally coherent and re-runs are
// bit-identical.

const (
	paperSeed   = 0xA57E11
	pigmentSeed = 0x51A9C0
	edgeSeed    = 0xE66E01
)

var paperWhite = C(0.965, 0.945, 0.905)

// contourMask marks occlusion / crease contours: object-id changes, depth
// discontinuities and sharp normal breaks. Pigment diffusion never crosses
// these pixels.
func contourMask(b *Buffers) []bool {
	w, h := b.W, b.H
	mask := make([]bool, w*h)
	normalBreak := func(i, j int) bool {
		n1, n2 := b.Nrm[i], b.Nrm[j]
		if n1.Len() < 1e-6 || n2.Len() < 1e-6 {
			return false
		}
		return n1.Dot(n2) < 0.55
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if x+1 < w {
				j := i + 1
				if b.ID[i] != b.ID[j] || depthJump(b.Dep[i], b.Dep[j]) ||
					normalBreak(i, j) {
					mask[i] = true
				}
			}
			if y+1 < h {
				j := i + w
				if b.ID[i] != b.ID[j] || depthJump(b.Dep[i], b.Dep[j]) ||
					normalBreak(i, j) {
					mask[i] = true
				}
			}
		}
	}
	return mask
}

func depthJump(a, c float64) bool {
	if math.IsInf(a, 1) && math.IsInf(c, 1) {
		return false
	}
	if math.IsInf(a, 1) || math.IsInf(c, 1) {
		return true
	}
	return math.Abs(a-c) > 0.06*math.Max(a, c)
}

// edgeDistance computes a chamfer distance transform (in pixels) to the
// nearest contour pixel, capped at maxD. Deterministic two-pass scan.
func edgeDistance(mask []bool, w, h int, maxD float64) []float64 {
	dist := make([]float64, w*h)
	for i := range dist {
		if mask[i] {
			dist[i] = 0
		} else {
			dist[i] = maxD
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if x > 0 {
				dist[i] = math.Min(dist[i], dist[i-1]+1)
			}
			if y > 0 {
				dist[i] = math.Min(dist[i], dist[i-w]+1)
				if x > 0 {
					dist[i] = math.Min(dist[i], dist[i-w-1]+1.4142)
				}
				if x+1 < w {
					dist[i] = math.Min(dist[i], dist[i-w+1]+1.4142)
				}
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			i := y*w + x
			if x+1 < w {
				dist[i] = math.Min(dist[i], dist[i+1]+1)
			}
			if y+1 < h {
				dist[i] = math.Min(dist[i], dist[i+w]+1)
				if x+1 < w {
					dist[i] = math.Min(dist[i], dist[i+w+1]+1.4142)
				}
				if x > 0 {
					dist[i] = math.Min(dist[i], dist[i+w-1]+1.4142)
				}
			}
		}
	}
	return dist
}

// diffuse bleeds pigment locally using jittered taps from the fixed noise
// field. Taps that would cross an occlusion contour (different object id or
// a depth jump) are rejected, so color never bleeds across silhouettes.
func diffuse(b *Buffers) []Color {
	w, h := b.W, b.H
	out := make([]Color, w*h)
	const taps = 10
	const radius = 2.6
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			sum := b.Col[i]
			weight := 1.0
			for k := 0; k < taps; k++ {
				ang := hashToUnit(hash3(x, y, k, pigmentSeed)) * 2 * math.Pi
				rad := radius * (0.4 + 0.6*hashToUnit(hash3(x, y, k+100, pigmentSeed)))
				sx := x + int(math.Round(math.Cos(ang)*rad))
				sy := y + int(math.Round(math.Sin(ang)*rad))
				if sx < 0 || sy < 0 || sx >= w || sy >= h {
					continue
				}
				j := sy*w + sx
				if b.ID[j] != b.ID[i] || depthJump(b.Dep[i], b.Dep[j]) {
					continue
				}
				sum = sum.Add(b.Col[j])
				weight++
			}
			out[i] = sum.Mul(1 / weight)
		}
	}
	return out
}

// Watercolor composites the final stylized image from the G-buffer.
func Watercolor(b *Buffers) []Color {
	w, h := b.W, b.H
	mask := contourMask(b)
	dist := edgeDistance(mask, w, h, 8)
	washed := diffuse(b)
	out := make([]Color, w*h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			// Keep part of the original shading so structure survives the wash.
			pig := b.Col[i].Lerp(washed[i], 0.55)

			// World-anchored pigment variation: sticks to surfaces, so it
			// is stable along the camera path and across re-runs.
			var vary float64
			if b.ID[i] > 0 {
				vary = fbm3(b.Pos[i].Mul(2.6), 4, pigmentSeed)
			} else {
				vary = 0.5
			}
			// Soft wash quantization for a hand-painted feel.
			density := 0.62 + 0.22*(vary-0.5)
			if b.ID[i] == 0 {
				// Sky: pale flat wash, paper shows through gently.
				density = 0.30
			}

			// Paper grain (fixed screen-space field): pigment settles into
			// the valleys of the paper, producing granulation.
			grain := fbm2(float64(x)*0.55, float64(y)*0.55, 4, paperSeed)
			density *= 0.80 + 0.42*grain
			// Dry-brush specks: high paper peaks catch less pigment.
			speck := valueNoise2(float64(x)*1.7, float64(y)*1.7, paperSeed+9)
			if speck > 0.93 {
				density *= 0.55
			}

			// Layered edge sedimentation: two pooling bands around the
			// contour, wobbled by a fixed low-frequency field so the edge
			// looks hand-drawn but never jitters between frames.
			wx := float64(x) + 2.2*(valueNoise2(float64(x)*0.22, float64(y)*0.22, edgeSeed)-0.5)
			wy := float64(y) + 2.2*(valueNoise2(float64(x)*0.22, float64(y)*0.22, edgeSeed+7)-0.5)
			d := sampleBilinear(dist, w, h, wx, wy)
			sed1 := math.Exp(-d * d / 1.6)  // tight dark rim
			sed2 := math.Exp(-d * d / 14.0) // broad pale halo
			edgeNoise := 0.7 + 0.6*valueNoise2(float64(x)*0.9, float64(y)*0.9, edgeSeed+13)
			sediment := (0.5*sed1 + 0.22*sed2) * edgeNoise

			// Subtractive-ish compositing over the paper.
			density = clamp01(density)
			col := paperWhite.Lerp(pig, density)
			darkPig := pig.Mul(0.45)
			col = col.Lerp(darkPig, clamp01(sediment))

			// Slight paper tint shows through everywhere.
			paperShade := 0.94 + 0.06*grain
			out[i] = col.Mul(paperShade).Clamp()
		}
	}
	return out
}

func sampleBilinear(f []float64, w, h int, x, y float64) float64 {
	x = math.Max(0, math.Min(float64(w-1), x))
	y = math.Max(0, math.Min(float64(h-1), y))
	x0 := int(x)
	y0 := int(y)
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	fx := x - float64(x0)
	fy := y - float64(y0)
	a := f[y0*w+x0]*(1-fx) + f[y0*w+x1]*fx
	c := f[y1*w+x0]*(1-fx) + f[y1*w+x1]*fx
	return a*(1-fy) + c*fy
}
