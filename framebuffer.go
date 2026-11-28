package main

import "image"

// Background is the opaque clear color shared by every render path.
var Background = Material{R: 0.93, G: 0.95, B: 0.98, A: 1}

// Framebuffer is a software render target. Color is kept as straight-alpha
// float64 components to avoid 8-bit rounding differences between the
// per-object and batched paths.
type Framebuffer struct {
	W, H  int
	color [][4]float64
	// depth stores the nearest fragment per pixel; depthID breaks ties.
	depth   []float64
	depthID []uint64
}

func NewFramebuffer(w, h int) *Framebuffer {
	n := w * h
	fb := &Framebuffer{
		W:       w,
		H:       h,
		color:   make([][4]float64, n),
		depth:   make([]float64, n),
		depthID: make([]uint64, n),
	}
	for i := range fb.color {
		fb.color[i] = [4]float64{Background.R, Background.G, Background.B, 1}
		fb.depth[i] = maxFloat
	}
	return fb
}

const maxFloat = float64(1<<63) - 1

// nearer reports whether (z, id) wins over the stored depth at idx.
// Smaller z is closer; equal depth breaks to the smaller stable ID, giving a
// deterministic result independent of submission order.
func (fb *Framebuffer) nearer(idx int, z float64, id uint64) bool {
	if z != fb.depth[idx] {
		return z < fb.depth[idx]
	}
	return id < fb.depthID[idx]
}

// drawOpaque writes an opaque fragment with depth rejection.
func (fb *Framebuffer) drawOpaque(idx int, z float64, o *Object) {
	if !fb.nearer(idx, z, o.ID) {
		return
	}
	m := o.Material
	fb.depth[idx] = z
	fb.depthID[idx] = o.ID
	fb.color[idx] = [4]float64{m.R, m.G, m.B, 1}
}

// drawTransparent blends one fragment using straight alpha "over" compositing,
// but only when it is not occluded by nearer geometry already in depth.
func (fb *Framebuffer) drawTransparent(idx int, z float64, o *Object) {
	if z > fb.depth[idx] {
		return
	}
	// Equal-depth ties are resolved by ID to match the opaque comparator.
	if z == fb.depth[idx] && o.ID > fb.depthID[idx] {
		return
	}
	m := o.Material
	dst := fb.color[idx]
	a := clamp01(m.A)
	outR := m.R*a + dst[0]*(1-a)
	outG := m.G*a + dst[1]*(1-a)
	outB := m.B*a + dst[2]*(1-a)
	fb.color[idx] = [4]float64{outR, outG, outB, 1}
}

// rasterize applies the correct fragment operation for one object.
func (fb *Framebuffer) rasterize(o *Object) {
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			z, ok := o.covers(x, y)
			if !ok {
				continue
			}
			idx := y*fb.W + x
			if o.Material.Transparent() {
				fb.drawTransparent(idx, z, o)
			} else {
				fb.drawOpaque(idx, z, o)
			}
		}
	}
}

// Image converts the float buffer to an 8-bit NRGBA image.
func (fb *Framebuffer) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, fb.W, fb.H))
	for i, c := range fb.color {
		img.Pix[4*i+0] = colorToByte(c[0])
		img.Pix[4*i+1] = colorToByte(c[1])
		img.Pix[4*i+2] = colorToByte(c[2])
		img.Pix[4*i+3] = colorToByte(c[3])
	}
	return img
}

func colorToByte(v float64) uint8 {
	v = clamp01(v)
	return uint8(v*255 + 0.5)
}
