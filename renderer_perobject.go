package main

// RenderPerObject is the reference, unbatched path.
//
// Opaque objects go first and establish per-pixel depth; transparent objects
// are then drawn strictly far-to-near with "over" blending. The depth test on
// every fragment guarantees near objects occlude farther ones regardless of
// submission order.
func RenderPerObject(scene *Scene, w, h int) *Framebuffer {
	fb := NewFramebuffer(w, h)

	for _, o := range scene.Objects() {
		if o.Material.Opaque() {
			fb.rasterize(o)
		}
	}

	var transparent []*Object
	for _, o := range scene.Objects() {
		if o.Material.Transparent() {
			transparent = append(transparent, o)
		}
	}
	for _, o := range transparentOrder(transparent) {
		fb.rasterize(o)
	}

	return fb
}
