package render

import (
	"image"
	"image/png"
	"os"

	"fabricball/internal/vec3"
)

func EncodePNG(path string, width, height int, pixels []vec3.V) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i, p := range pixels {
		c := vec3.Clamp01(p)
		off := i * 4
		img.Pix[off+0] = color8(c.X)
		img.Pix[off+1] = color8(c.Y)
		img.Pix[off+2] = color8(c.Z)
		img.Pix[off+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func color8(x float64) uint8 {
	v := int(x*255 + 0.5)
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
