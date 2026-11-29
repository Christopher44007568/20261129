package main

import (
	"image"
	"math"
)

// debugField renders the stroke field itself: dark surface base plus colored
// direction glyphs. Hue encodes the field angle so orientation differences
// between grass, walls, roofs and foliage are immediately visible.
func debugField(fb *Framebuffer, fld *Field) *image.RGBA {
	w, h := fb.W, fb.H
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		if fb.Pix[i].Hit {
			img.Pix[i*4+0] = 0x20
			img.Pix[i*4+1] = 0x24
			img.Pix[i*4+2] = 0x22
		} else {
			img.Pix[i*4+0] = skyR
			img.Pix[i*4+1] = skyG
			img.Pix[i*4+2] = skyB
		}
		img.Pix[i*4+3] = 255
	}
	step := 16
	for y := step / 2; y < h; y += step {
		for x := step / 2; x < w; x += step {
			i := y*w + x
			p := fb.Pix[i]
			if !p.Hit || fld.Edge[i] {
				continue
			}
			dir := fld.Dir[i]
			r, g, b := angleColor(fld.Angle[i])
			// Glyph length scales with surface type; grass stays upright,
			// roofs follow the ridge, foliage curls with the light field.
			length := 5.0
			if p.Mat == MatGrass || p.Mat == MatRoof {
				length = 6.5
			}
			drawGlyph(img, w, h, float64(x), float64(y), dir, length,
				float64(r), float64(g), float64(b))
		}
	}
	return img
}

func angleColor(angle float64) (byte, byte, byte) {
	t := (angle + 3.14159265) / (2 * 3.14159265)
	hue := t * 6
	c := 1.0
	x := 1 - math.Abs(math.Mod(hue, 2)-1)
	var rf, gf, bf float64
	switch {
	case hue < 1:
		rf, gf, bf = c, x, 0
	case hue < 2:
		rf, gf, bf = x, c, 0
	case hue < 3:
		rf, gf, bf = 0, c, x
	case hue < 4:
		rf, gf, bf = 0, x, c
	case hue < 5:
		rf, gf, bf = x, 0, c
	default:
		rf, gf, bf = c, 0, x
	}
	m := 0.35
	return clampByte((rf + m) * 255), clampByte((gf + m) * 255), clampByte((bf + m) * 255)
}

func drawGlyph(img *image.RGBA, w, h int, cx, cy float64, dir Vec3, length, r, g, b float64) {
	half := length / 2
	n := int(length*2 + 1)
	for k := 0; k <= n; k++ {
		t := -half + length*float64(k)/float64(n)
		px := int(cx + dir.X*t + 0.5)
		py := int(cy - dir.Y*t + 0.5)
		if px < 0 || py < 0 || px >= w || py >= h {
			continue
		}
		di := (py*w + px) * 4
		img.Pix[di+0] = clampByte(r)
		img.Pix[di+1] = clampByte(g)
		img.Pix[di+2] = clampByte(b)
	}
}
