package main

import "image"

// DiffImage renders a mismatch map between two framebuffers.
// Equal pixels are copied through; differing pixels are painted solid red so
// discrepancies are visible at a glance.
func DiffImage(a, b *Framebuffer) (*image.NRGBA, int) {
	if a.W != b.W || a.H != b.H {
		panic("diff: framebuffer dimensions differ")
	}
	out := image.NewNRGBA(image.Rect(0, 0, a.W, a.H))
	mismatches := 0
	for i := range a.color {
		c := a.color[i]
		if c != b.color[i] {
			mismatches++
			out.Pix[4*i+0] = 255
			out.Pix[4*i+1] = 0
			out.Pix[4*i+2] = 0
			out.Pix[4*i+3] = 255
			continue
		}
		out.Pix[4*i+0] = colorToByte(c[0])
		out.Pix[4*i+1] = colorToByte(c[1])
		out.Pix[4*i+2] = colorToByte(c[2])
		out.Pix[4*i+3] = colorToByte(c[3])
	}
	return out, mismatches
}

// Equal reports whether two framebuffers hold identical float color values.
func Equal(a, b *Framebuffer) bool {
	if a.W != b.W || a.H != b.H {
		return false
	}
	for i := range a.color {
		if a.color[i] != b.color[i] {
			return false
		}
	}
	return true
}
