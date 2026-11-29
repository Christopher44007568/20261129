package surface

import (
	"image"
	"image/color"
	"math"
)

// hsv2rgb converts HSV (h in radians, s,v in [0,1]) to 8-bit RGB.
func hsv2rgb(hRad, s, v float64) (uint8, uint8, uint8) {
	h := math.Mod(hRad, 2*math.Pi)
	if h < 0 {
		h += 2 * math.Pi
	}
	c := v * s
	hp := h / (math.Pi / 3)
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	var r, g, b float64
	switch {
	case hp < 1:
		r, g, b = c, x, 0
	case hp < 2:
		r, g, b = x, c, 0
	case hp < 3:
		r, g, b = 0, c, x
	case hp < 4:
		r, g, b = 0, x, c
	case hp < 5:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := v - c
	return toByte(r + m), toByte(g + m), toByte(b + m)
}

// SaveMaskSheet composites four diagnostic masks into a 2N x 2N image:
//
//	TL  scratch depth mask (black bg, red encodes cut depth)
//	TR  semantic segmentation (green metal, red groove, cyan fine scratches)
//	BL  grayscale height field
//	BR  direction mask (HSV hue follows feature tangent, dark bg)
func SaveMaskSheet(path string, hf *HeightField) error {
	n := hf.N
	out := image.NewRGBA(image.Rect(0, 0, 2*n, 2*n))

	lo, hi := math.Inf(1), math.Inf(-1)
	for _, h := range hf.H {
		lo = math.Min(lo, h)
		hi = math.Max(hi, h)
	}

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := hf.idx(x, y)
			scratch := hf.Scratch[i]
			groove := hf.Groove[i]
			burr := hf.Burr[i]

			// TL: depth of fine scratches in the red channel.
			tl := color.RGBA{
				R: toByte(scratch * 0.87),
				G: 0,
				B: toByte(scratch * 0.07),
				A: 255,
			}
			// TR: semantic regions.
			tr := color.RGBA{R: 0, G: 105, B: 0, A: 255} // bare metal green
			if groove > 0.05 {
				k := clamp(groove, 0, 1)
				tr = color.RGBA{
					R: toByte(lerp(0, 190, k)),
					G: toByte(lerp(105, 0, k)),
					B: 0,
					A: 255,
				}
			}
			if scratch <= 0.25 && burr > 0.6 && groove < 0.15 {
				// rim burr tints toward yellow/orange
				tr.R = maxB(tr.R, toByte(burr*0.6))
				tr.G = maxB(tr.G, toByte(burr*0.32))
			}
			if scratch > 0.25 {
				// fine scratches read cyan over the green bare-metal base
				k := clamp(scratch, 0, 1)
				tr.R = toByte(lerp(float64(tr.R), 0, k) * 0.4)
				tr.G = toByte(lerp(float64(tr.G), 170, k))
				tr.B = toByte(lerp(float64(tr.B), 235, k))
			}

			// BL: grayscale height.
			gray := toByte((hf.H[i] - lo) / (hi - lo))
			bl := color.RGBA{R: gray, G: gray, B: gray, A: 255}

			// BR: direction encoded as HSV hue along the feature tangent.
			angle := math.Atan2(hf.DirY[i], hf.DirX[i])
			feature := groove > 0.08 || scratch > 0.25
			sat := 0.78
			val := 0.16
			if feature {
				val = 0.82
			} else {
				// bare-metal background rests at a dark green hue
				angle = 2.35
				sat = 0.45
			}
			hr, hg, hb := hsv2rgb(angle, sat, val)
			br := color.RGBA{R: hr, G: hg, B: hb, A: 255}

			out.SetRGBA(x, y, tl)
			out.SetRGBA(x+n, y, tr)
			out.SetRGBA(x, y+n, bl)
			out.SetRGBA(x+n, y+n, br)
		}
	}
	return writePNG(path, out)
}

func maxB(a, b uint8) uint8 {
	if a > b {
		return a
	}
	return b
}
