package main

import "sort"

// View holds the per-layer images of the scene from one camera position.
type View struct {
	T      float64
	Layers []*FImage
}

func NewView(t float64) *View {
	v := &View{T: t, Layers: make([]*FImage, len(layers))}
	for li := range layers {
		v.Layers[li] = RenderLayer(li, t)
	}
	return v
}

// Composite flattens the layer stack at camera t into the ImgW x ImgH frame
// (cropping the Pad overscan). Layer order is rebuilt per pixel from
// screen-space depth, so crossing tilted layers (GLASS A vs GLASS B) flip
// their occlusion order depending on camera position.
func (v *View) Composite() *FImage {
	out := NewFImage(ImgW, ImgH)
	// Depth order depends only on the column, so precompute it per column.
	colOrder := make([][]int, ImgW)
	for x := 0; x < ImgW; x++ {
		order := make([]int, len(layers))
		depths := make([]float64, len(layers))
		for li := range layers {
			order[li] = li
			depths[li] = layers[li].DepthAt(float64(x), v.T)
		}
		sort.Slice(order, func(a, b int) bool {
			return depths[order[a]] > depths[order[b]] // far first
		})
		colOrder[x] = order
	}
	// Layers may be padded (source views) or frame-sized (warped layers).
	off := (v.Layers[0].W - ImgW) / 2
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			var r, g, b, a float64
			for _, li := range colOrder[x] {
				i := (y*v.Layers[li].W + x + off) * 4
				p := v.Layers[li].P
				sa := p[i+3]
				r = p[i+0] + r*(1-sa)
				g = p[i+1] + g*(1-sa)
				b = p[i+2] + b*(1-sa)
				a = sa + a*(1-sa)
			}
			i := (y*ImgW + x) * 4
			out.P[i+0], out.P[i+1], out.P[i+2], out.P[i+3] = r, g, b, a
		}
	}
	return out
}
