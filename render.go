package main

import (
	"image"
	"math"
	"math/rand"
	"sync"
)

// RenderConfig controls resolution and anti-aliasing of one render.
type RenderConfig struct {
	Width, Height int
	Samples       int
	Yaw, Pitch    float64
	Dist          float64
	FOV           float64
}

// Render traces one scene into an RGBA image, one goroutine per row.
func Render(scene Scene, cfg RenderConfig) *image.RGBA {
	aspect := float64(cfg.Width) / float64(cfg.Height)
	cam := NewCamera(Vec3{}, cfg.Dist, cfg.Yaw, cfg.Pitch, cfg.FOV, aspect)
	ground := &Ground{Y: -1.35, Color: Vec3{0.12, 0.16, 0.22}}
	objects := append([]Object{scene.Gem}, scene.Objects...)
	objects = append(objects, ground)
	tracer := &Tracer{Objects: objects}

	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	rngs := make([]*rand.Rand, cfg.Height)
	for y := range rngs {
		rngs[y] = rand.New(rand.NewSource(int64(y)*1_000_003 + 7))
	}

	var wg sync.WaitGroup
	for y := 0; y < cfg.Height; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			rng := rngs[y]
			for x := 0; x < cfg.Width; x++ {
				col := Vec3{}
				for s := 0; s < cfg.Samples; s++ {
					jx := (rng.Float64() - 0.5) / float64(cfg.Width)
					jy := (rng.Float64() - 0.5) / float64(cfg.Height)
					u := (2*(float64(x)+0.5)/float64(cfg.Width) - 1) + jx
					v := (1 - 2*(float64(y)+0.5)/float64(cfg.Height)) + jy
					col = col.Add(tracer.Trace(cam.RayAt(u, v), mediumStack{}, maxBounce, 0))
				}
				col = col.Scale(1.0 / float64(cfg.Samples))
				r, g, b := postProcess(col)
				putPixel(img, x, y, r, g, b)
			}
		}(y)
	}
	wg.Wait()
	return img
}

// postProcess applies exposure, ACES-style filmic compression and gamma.
func postProcess(c Vec3) (r, g, b uint8) {
	c = c.Scale(1.05)
	toned := Vec3{aces(c.X), aces(c.Y), aces(c.Z)}
	toned = toned.Clamp01()
	return toByte(math.Pow(toned.X, 1/2.2)),
		toByte(math.Pow(toned.Y, 1/2.2)),
		toByte(math.Pow(toned.Z, 1/2.2))
}

func aces(x float64) float64 {
	// Narkowicz ACES filmic curve; passes through (0,0) and (1,~0.8).
	const a, b, cc, d, e = 2.51, 0.03, 2.43, 0.59, 0.14
	return clamp01((x * (a*x + b)) / (x*(cc*x+d) + e))
}

func toByte(x float64) uint8 {
	v := clamp01(x) * 255
	return uint8(v + 0.5)
}

func putPixel(img *image.RGBA, x, y int, r, g, b uint8) {
	i := img.PixOffset(x, y)
	img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, 255
}
