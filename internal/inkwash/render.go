package inkwash

import (
	"image"
	"image/png"
	"io"
)

type scene struct {
	name   string
	seed   uint64
	layers []*layer
}

func render(w, h int, s scene) *image.NRGBA {
	p := newPaper(w, h, s.seed^0xd1b54a32d192ed03)
	canvas := make([]float32, w*h*3)
	for i := 0; i < w*h; i++ {
		r, g, b := p.rgbAt(i)
		canvas[i*3] = r
		canvas[i*3+1] = g
		canvas[i*3+2] = b
	}
	for _, l := range s.layers {
		l.prepare()
		l.composite(canvas, p)
		l.mask, l.ink = nil, nil
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4] = toByte(canvas[i*3])
		img.Pix[i*4+1] = toByte(canvas[i*3+1])
		img.Pix[i*4+2] = toByte(canvas[i*3+2])
		img.Pix[i*4+3] = 255
	}
	return img
}

func toByte(v float32) uint8 {
	x := float64(v)
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 255
	}
	// A mild S-curve restores the soft paper highlights without blocking ink.
	x = x*0.96 + x*x*(3-2*x)*0.04
	return uint8(x*255 + 0.5)
}

func encodePNG(w io.Writer, img image.Image) error {
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(w, img)
}
