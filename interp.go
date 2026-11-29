package main

import "math"

// Interpolator reconstructs a novel view at Target from sparse source views.
type Interpolator struct {
	Target  float64
	Sources []*View
	// Conf is the per-pixel confidence in [0,1].
	Conf *FImage
}

func NewInterpolator(target float64, camTs []float64) *Interpolator {
	src := make([]*View, len(camTs))
	for i, t := range camTs {
		src[i] = NewView(t)
	}
	return &Interpolator{Target: target, Sources: src}
}

// viewWeight falls off with the cube of camera distance: nearby views
// dominate, but every sparse sample still contributes.
func viewWeight(camT, target float64) float64 {
	d := math.Abs(camT - target)
	return 1 / math.Pow(d+0.08, 3)
}

// layerViewWeight combines the view weight with a parallax term: for
// high-parallax (near) layers the closest views are trusted even more,
// because distant views suffer larger disocclusion around them.
func layerViewWeight(li int, camT, target float64) float64 {
	near := 1 + layers[li].Parallax*math.Max(0, 1-math.Abs(camT-target))*4
	return viewWeight(camT, target) * near
}

// NormalizedWeights returns the per-view combined weight for a layer,
// normalized to sum to 1. Used by the sheet's weight diagram.
func NormalizedWeights(li int, camTs []float64, target float64) []float64 {
	w := make([]float64, len(camTs))
	sum := 0.0
	for i, t := range camTs {
		w[i] = layerViewWeight(li, t, target)
		sum += w[i]
	}
	for i := range w {
		w[i] /= sum
	}
	return w
}

// warpLayer blends all source views into the target camera for one layer.
// It also returns the per-pixel cross-view variance (disagreement), which
// flags disocclusion bands and drives the confidence map.
func (ip *Interpolator) warpLayer(li int) (*FImage, []float64) {
	out := NewFImage(ImgW, ImgH)
	variance := make([]float64, ImgW*ImgH)
	w := make([]float64, len(ip.Sources))
	sum := 0.0
	for i, v := range ip.Sources {
		w[i] = layerViewWeight(li, v.T, ip.Target)
		sum += w[i]
	}
	for i := range w {
		w[i] /= sum
	}
	shift := layers[li].Parallax * ImgW
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			var r, g, b, a float64
			var r2, g2, b2 float64
			for i, v := range ip.Sources {
				// A point at target x sits at x + (t-target)*parallax*W
				// in the source view (+Pad for the overscan).
				sx := float64(x) + (v.T-ip.Target)*shift + Pad
				sr, sg, sb, sa := v.Layers[li].Sample(sx, float64(y))
				r += w[i] * sr
				g += w[i] * sg
				b += w[i] * sb
				a += w[i] * sa
				r2 += w[i] * sr * sr
				g2 += w[i] * sg * sg
				b2 += w[i] * sb * sb
			}
			o := (y*ImgW + x) * 4
			out.P[o+0], out.P[o+1], out.P[o+2], out.P[o+3] = r, g, b, a
			variance[y*ImgW+x] = (r2 - r*r) + (g2 - g*g) + (b2 - b*b)
		}
	}
	return out, variance
}

// Render reconstructs the target view: warp every layer, then composite
// with the depth order rebuilt for the target camera.
func (ip *Interpolator) Render() *FImage {
	warped := make([]*FImage, len(layers))
	vars := make([][]float64, len(layers))
	for li := range layers {
		warped[li], vars[li] = ip.warpLayer(li)
	}
	v := &View{T: ip.Target, Layers: warped}
	out := v.Composite()
	ip.Conf = ip.buildConfidence(warped, vars)
	return out
}

// buildConfidence marks how trustworthy each reconstructed pixel is.
// Confidence drops for high-parallax (near) content because the sparse
// camera gap leaves larger disocclusions, and wherever the warped source
// views disagree (occlusion boundaries, specular sweep).
func (ip *Interpolator) buildConfidence(warped []*FImage, vars [][]float64) *FImage {
	conf := NewFImage(ImgW, ImgH)
	// sparsest gap around the target between adjacent source cameras
	ts := make([]float64, len(ip.Sources))
	for i, v := range ip.Sources {
		ts[i] = v.T
	}
	gap := 0.0
	for _, t := range ts {
		d := math.Abs(t - ip.Target)
		if gap == 0 || d < gap {
			gap = d
		}
	}
	gapNorm := clamp(gap/0.5, 0, 1.5) // 0.5+ camera spacing = sparse
	// Disocclusion risk: horizontal distance to each layer's silhouettes.
	// A background pixel within (dp * gap * W) of a nearer silhouette may
	// be hidden in every source view, so confidence must drop there.
	par := make([]float64, len(layers))
	for li := range layers {
		par[li] = layers[li].Parallax
	}
	band := make([]float64, len(layers))
	strength := make([]float64, len(layers))
	dist := make([][]float64, len(layers))
	for li := range layers {
		pNext := 0.0
		for lj := range layers {
			if layers[lj].Parallax < par[li] && layers[lj].Parallax > pNext {
				pNext = layers[lj].Parallax
			}
		}
		band[li] = math.Min((par[li]-pNext)*gap*ImgW, 9)
		dist[li] = edgeDistance(warped[li])
		strength[li] = edgeStrength(warped[li])
		band[li] *= 0.4 + 0.6*strength[li]
	}
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			// nearest visible layer at this pixel (target depth order)
			nearP := 0.0
			bestD := math.Inf(1)
			disagree := 0.0
			for li := range layers {
				i := (y*ImgW + x) * 4
				a := warped[li].P[i+3]
				d := layers[li].DepthAt(float64(x), ip.Target)
				if a > 0.35 && d < bestD {
					bestD = d
					nearP = layers[li].Parallax
					disagree = vars[li][y*ImgW+x]
				}
			}
			risk := 0.0
			for li := range layers {
				d := dist[li][y*ImgW+x]
				if d < band[li] {
					r := (1 - d/band[li]) * strength[li]
					if r > risk {
						risk = r
					}
				}
			}
			c := 0.865 - 0.45*nearP*gapNorm - 0.36*risk - 25*disagree
			c = clamp(c, 0.05, 1)
			i := (y*ImgW + x) * 4
			conf.P[i+0], conf.P[i+1], conf.P[i+2], conf.P[i+3] = c, c, c, 1
		}
	}
	return conf
}

// edgeStrength normalizes a layer's max horizontal alpha gradient to ~1.
func edgeStrength(layer *FImage) float64 {
	maxg := 0.0
	for y := 0; y < ImgH; y++ {
		for x := 1; x < ImgW-1; x++ {
			g := math.Abs(layer.P[(y*ImgW+x+1)*4+3] - layer.P[(y*ImgW+x-1)*4+3])
			if g > maxg {
				maxg = g
			}
		}
	}
	return clamp(maxg/0.5, 0, 1)
}

// edgeDistance computes, per pixel, the horizontal distance to the nearest
// alpha edge of the layer (two-pass per-row transform, capped at 64 px).
func edgeDistance(layer *FImage) []float64 {
	const cap = 64.0
	d := make([]float64, ImgW*ImgH)
	for y := 0; y < ImgH; y++ {
		row := d[y*ImgW : (y+1)*ImgW]
		for x := 0; x < ImgW; x++ {
			xl := x - 1
			if xl < 0 {
				xl = 0
			}
			xr := x + 1
			if xr >= ImgW {
				xr = ImgW - 1
			}
			g := math.Abs(layer.P[(y*ImgW+xr)*4+3] - layer.P[(y*ImgW+xl)*4+3])
			if g > 0.15 {
				row[x] = 0
			} else {
				row[x] = cap
			}
		}
		for x := 1; x < ImgW; x++ {
			if row[x-1]+1 < row[x] {
				row[x] = row[x-1] + 1
			}
		}
		for x := ImgW - 2; x >= 0; x-- {
			if row[x+1]+1 < row[x] {
				row[x] = row[x+1] + 1
			}
		}
	}
	return d
}
