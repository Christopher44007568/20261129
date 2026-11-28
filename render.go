package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
)

// Camera is a simple pinhole camera.
type Camera struct {
	Pos    Vec3
	Target Vec3
	Fov    float64 // vertical fov in degrees
}

func (cam Camera) ray(nx, ny, aspect float64) Vec3 {
	fwd := cam.Target.Sub(cam.Pos).Norm()
	right := fwd.Cross(V(0, 1, 0)).Norm()
	up := right.Cross(fwd).Norm()
	tanH := math.Tan(cam.Fov * math.Pi / 360)
	return fwd.Add(right.Mul(nx * tanH * aspect)).Add(up.Mul(ny * tanH)).Norm()
}

// bakeProbe renders the scene into a cubemap at the probe center.
func bakeProbe(sc *Scene, size int) *Cubemap {
	cube := NewCubemap(size)
	var wg sync.WaitGroup
	for f := 0; f < 6; f++ {
		wg.Add(1)
		go func(face int) {
			defer wg.Done()
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					u := (float64(x) + 0.5) / float64(size)
					v := (float64(y) + 0.5) / float64(size)
					d := dirFromFaceUV(face, u, v)
					col := V(0.01, 0.01, 0.015)
					if h, ok := sc.intersect(sc.ProbeCenter, d); ok {
						col = sc.shadeDirect(h)
					}
					cube.Set(face, x, y, col)
				}
			}
		}(f)
	}
	wg.Wait()
	cube.BuildMips()
	cube.FixSeams()
	return cube
}

// frameStats collects per-frame quality counters for the report.
type frameStats struct {
	blackPixels  int64
	boxInside    int64
	boxFallback  int64
	samplesTaken int64
}

// renderFrame renders one camera to a PNG and gathers reflection stats.
func renderFrame(sc *Scene, cube *Cubemap, cam Camera, w, h, spp int, path string) (frameStats, error) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var st frameStats
	aspect := float64(w) / float64(h)
	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	rows := make(chan int, h)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := 0; x < w; x++ {
					acc := V(0, 0, 0)
					for sy := 0; sy < spp; sy++ {
						for sx := 0; sx < spp; sx++ {
							atomic.AddInt64(&st.samplesTaken, 1)
							px := (float64(x) + (float64(sx)+0.5)/float64(spp)) / float64(w)
							py := (float64(y) + (float64(sy)+0.5)/float64(spp)) / float64(h)
							nx := 2*px - 1
							ny := 1 - 2*py
							rd := cam.ray(nx, ny, aspect)
							acc = acc.Add(sampleScene(sc, cube, cam.Pos, rd, &st))
						}
					}
					col := tonemap(acc.Mul(1 / float64(spp*spp)))
					if col.R == 0 && col.G == 0 && col.B == 0 {
						atomic.AddInt64(&st.blackPixels, 1)
					}
					img.SetRGBA(x, y, col)
				}
			}
		}()
	}
	for y := 0; y < h; y++ {
		rows <- y
	}
	close(rows)
	wg.Wait()

	f, err := os.Create(path)
	if err != nil {
		return st, err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return st, err
	}
	return st, nil
}

// sampleScene traces one camera ray and shades the hit, counting how the
// reflection lookup was resolved (projected inside the proxy vs fallback).
func sampleScene(sc *Scene, cube *Cubemap, ro, rd Vec3, st *frameStats) Vec3 {
	h, ok := sc.intersect(ro, rd)
	if !ok {
		return V(0.01, 0.01, 0.015)
	}
	if h.Mat.Reflectivity > 0 {
		if insideBox(h.P, sc.ProxyMin, sc.ProxyMax) {
			atomic.AddInt64(&st.boxInside, 1)
		} else {
			atomic.AddInt64(&st.boxFallback, 1)
		}
	}
	return sc.shadeReflective(h, rd, cube)
}

// tonemap applies Reinhard compression and gamma, then converts to RGBA.
func tonemap(c Vec3) color.RGBA {
	conv := func(x float64) uint8 {
		x = x / (1 + x)
		x = math.Pow(clamp01(x), 1/2.2)
		return uint8(math.Round(x * 255))
	}
	return color.RGBA{R: conv(c.X), G: conv(c.Y), B: conv(c.Z), A: 255}
}
