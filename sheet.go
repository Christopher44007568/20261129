package impostor

import (
	"image"
	"image/color"
	"math"
)

var panelBackground = color.NRGBA{R: 9, G: 15, B: 21, A: 255}

func ComposeHorizontal(panels []*ShadedImage, gap int) *image.NRGBA {
	if len(panels) == 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	w, h := 0, 0
	for _, p := range panels {
		w += p.Width
		h = max(h, p.Height)
	}
	w += gap * (len(panels) - 1)
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	fillNRGBA(dst, panelBackground)
	x := 0
	for _, p := range panels {
		drawPanel(dst, p, x, (h-p.Height)/2, p.Width, p.Height)
		x += p.Width + gap
	}
	return dst
}

func BuildAngleSheet(a *Atlas, pitchIdx, cols, tileW, tileH int, normalOnly bool) *image.NRGBA {
	if cols < 1 {
		cols = 6
	}
	count := len(a.Yaws)
	rows := int(math.Ceil(float64(count) / float64(cols)))
	const gap, margin = 3, 8
	w := cols*tileW + (cols-1)*gap + margin*2
	h := rows*tileH + (rows-1)*gap + margin*2
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	fillNRGBA(dst, panelBackground)
	for i := 0; i < count; i++ {
		frame := a.frame(pitchIdx, i)
		var img *ShadedImage
		if normalOnly {
			img = frame.normalPreview()
		} else {
			cam := OrbitCamera(frame.Yaw, frame.Pitch, a.Distance, frame.Width, frame.Height)
			img = ShadeGBuffer(frame.ToGBuffer(), cam, DefaultLighting())
		}
		x := margin + (i%cols)*(tileW+gap)
		y := margin + (i/cols)*(tileH+gap)
		drawPanel(dst, img, x, y, tileW, tileH)
	}
	return dst
}

func CompositeOver(img *ShadedImage, bg color.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, img.Width, img.Height))
	fillNRGBA(dst, bg)
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			i := y*img.Width + x
			blendNRGBA(dst, x, y, color.NRGBA{
				R: img.Pix[i*4+0],
				G: img.Pix[i*4+1],
				B: img.Pix[i*4+2],
				A: img.Pix[i*4+3],
			})
		}
	}
	return dst
}
