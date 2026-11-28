package main

import (
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

// Scene configures one rendered view and its moisture behavior.
type Scene struct {
	Name         string
	W, H         int
	Faces        []*Face
	Wet          func(s *Surface, x, y int, nz *valueNoise) float64
	CrackSeeds   int
	Aggregates   int
	RainCount    int
	RainDir      Pt
	RainStrength float64
	Seed         int64
	SkyTop       [3]float64
	SkyBottom    [3]float64
}

type rgb struct{ r, g, b float64 }

func (c rgb) scaled(k float64) rgb { return rgb{c.r * k, c.g * k, c.b * k} }

func blend(a, b rgb, t float64) rgb {
	return rgb{
		r: lerp(a.r, b.r, t),
		g: lerp(a.g, b.g, t),
		b: lerp(a.b, b.b, t),
	}
}

// Render produces the frame and writes it to outDir/<scene>.png.
func (sc *Scene) Render(outDir string) (string, error) {
	s := NewSurface(sc.W, sc.H)
	for _, f := range sc.Faces {
		s.Add(f)
	}
	nz := newValueNoise(sc.Seed)
	rng := rand.New(rand.NewSource(sc.Seed + 7))

	wet := make([]float64, sc.W*sc.H)
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			if s.FaceAt(x, y) > 0 {
				wet[s.idx(x, y)] = clamp01(sc.Wet(s, x, y, nz))
			}
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, sc.W, sc.H))
	paintSky(img, sc)
	paintConcrete(img, s, nz, sc)
	paintAggregates(img, s, rng, sc)
	applyWetness(img, s, wet, sc)
	paintCracks(img, s, nz, rng, wet, sc)
	paintMoss(img, s, nz, wet, sc)
	paintRain(img, s, rng, wet, sc)
	paintPuddles(img, s, nz, wet, sc)

	path := filepath.Join(outDir, sc.Name+".png")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return "", err
	}
	return path, nil
}

func paintSky(img *image.RGBA, sc *Scene) {
	for y := 0; y < sc.H; y++ {
		t := float64(y) / float64(sc.H-1)
		c := rgb{
			r: lerp(sc.SkyTop[0], sc.SkyBottom[0], t),
			g: lerp(sc.SkyTop[1], sc.SkyBottom[1], t),
			b: lerp(sc.SkyTop[2], sc.SkyBottom[2], t),
		}
		for x := 0; x < sc.W; x++ {
			setRGB(img, x, y, c)
		}
	}
}

func setRGB(img *image.RGBA, x, y int, c rgb) {
	o := img.PixOffset(x, y)
	img.Pix[o+0] = sat8(c.r)
	img.Pix[o+1] = sat8(c.g)
	img.Pix[o+2] = sat8(c.b)
	img.Pix[o+3] = 255
}

func getRGB(img *image.RGBA, x, y int) rgb {
	o := img.PixOffset(x, y)
	return rgb{
		r: float64(img.Pix[o+0]) / 255,
		g: float64(img.Pix[o+1]) / 255,
		b: float64(img.Pix[o+2]) / 255,
	}
}

func sat8(v float64) uint8 {
	v = clamp01(v) * 255
	return uint8(math.Round(v))
}
