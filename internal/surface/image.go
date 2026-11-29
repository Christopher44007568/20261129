package surface

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// tonemap applies a filmic-ish ACES approximation and gamma encoding.
func tonemap(x float64) float64 {
	// soft shoulder exposure followed by gamma 2.2; calibrated so flat steel
	// lands near the mid-gray of the reference plates.
	x = clamp(x*1.05, 0, 2)
	lin := x / (1 + x*0.85)
	return math.Pow(clamp(lin, 0, 1), 1/2.2)
}

func toByte(x float64) uint8 {
	v := int(math.Round(clamp(x, 0, 1) * 255))
	return uint8(v)
}

// SaveRender writes a tonemapped RGB PNG.
func SaveRender(path string, img [][3]float64) error {
	n := int(math.Sqrt(float64(len(img))))
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	for i, px := range img {
		x, y := i%n, i/n
		out.SetRGBA(x, y, color.RGBA{
			R: toByte(tonemap(px[0])),
			G: toByte(tonemap(px[1])),
			B: toByte(tonemap(px[2])),
			A: 255,
		})
	}
	return writePNG(path, out)
}

// SaveHeight normalizes the height field to a grayscale PNG.
func SaveHeight(path string, hf *HeightField) error {
	n := hf.N
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, h := range hf.H {
		if h < lo {
			lo = h
		}
		if h > hi {
			hi = h
		}
	}
	out := image.NewGray(image.Rect(0, 0, n, n))
	for i, h := range hf.H {
		t := (h - lo) / (hi - lo)
		out.SetGray(i%n, i/n, color.Gray{Y: toByte(t)})
	}
	return writePNG(path, out)
}

// SaveNormal writes the tangent-space normal map (xy in [0,1], z remapped).
func SaveNormal(path string, nf *NormalField) error {
	n := nf.N
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	for i := 0; i < n*n; i++ {
		x, y := i%n, i/n
		out.SetRGBA(x, y, color.RGBA{
			R: toByte(nf.NX[i]*0.5 + 0.5),
			G: toByte(nf.NY[i]*0.5 + 0.5),
			B: toByte(nf.NZ[i]*0.5 + 0.5),
			A: 255,
		})
	}
	return writePNG(path, out)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
