package render

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	"ferrous/sim"
)

// Camera is a simple pinhole camera looking toward -Z by convention.
type Camera struct {
	Origin  Vec3
	Forward Vec3
	Up      Vec3
	FovY    float64
	Width   int
	Height  int
}

func (c Camera) basis() (right, up, forward Vec3) {
	forward = c.Forward.Norm()
	right = forward.Cross(c.Up).Norm()
	up = right.Cross(forward).Norm()
	return right, up, forward
}

// Renderer owns the deterministic per-pixel RNG stream.
type Renderer struct {
	Scene   *Scene
	Cam     Camera
	Bounces int
}

// Render produces an 8-bit RGBA image with 2x2 supersampling.
func (r *Renderer) Render(seed uint64) *image.RGBA {
	w, h := r.Cam.Width, r.Cam.Height
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	right, up, forward := r.Cam.basis()
	scale := math.Tan(r.Cam.FovY / 2)
	aspect := float64(w) / float64(h)

	workers := runtime.NumCPU()
	rows := make(chan int, h)
	for y := 0; y < h; y++ {
		rows <- y
	}
	close(rows)
	var wg sync.WaitGroup
	for k := 0; k < workers; k++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for y := range rows {
				for x := 0; x < w; x++ {
					// Per-pixel deterministic stream: results must not depend
					// on goroutine scheduling or worker count.
					pixelSeed := seed ^ uint64(x)*0x9E3779B1 ^ uint64(y)*0xC2B2AE3D
					rng := sim.NewPCG(pixelSeed)
					acc := Vec3{}
					const spp = 4
					for sy := 0; sy < 2; sy++ {
						for sx := 0; sx < 2; sx++ {
							// Normalize each axis by its own pixel count so the
							// image aspect is carried entirely by `aspect`.
							ndcX := ((float64(x)+(float64(sx)+0.5)/2)/float64(w))*2 - 1
							ndcY := 1 - ((float64(y)+(float64(sy)+0.5)/2)/float64(h))*2
							dir := forward.
								Add(right.Scale(ndcX * aspect * scale)).
								Add(up.Scale(ndcY * scale)).Norm()
							acc = acc.Add(r.cast(r.Cam.Origin, dir, rng.Float64, 0))
						}
					}
					acc = acc.Scale(1.0 / spp)
					r8, g8, b8, _ := toneMap(acc)
					img.Set(x, y, color.RGBA{r8, g8, b8, 255})
				}
			}
		}(k)
	}
	wg.Wait()
	return img
}

// cast follows a small number of bounces; only glossy floor/plinth reflections
// spawn secondary rays, keeping the cost bounded.
func (r *Renderer) cast(origin, dir Vec3, rngFunc func() float64, depth int) Vec3 {
	h, ok := r.Scene.trace(origin, dir)
	if !ok {
		return r.Scene.environment(dir)
	}
	view := dir.Norm()
	if h.Fog >= 0.95 {
		fog := h.FogColor
		if fog == (Vec3{}) {
			fog = r.Scene.environment(view)
		}
		return fog
	}
	color := r.Scene.shade(h, view, rngFunc)

	if depth < r.Bounces {
		// Rough surfaces blur away mirror reflections; keep the floor as a
		// subtle sheen rather than a perfect mirror.
		reflectivity := (0.04 + 0.5*h.Mat.Metalness) *
			powf(1-clampf(h.Mat.Rough, 0, 1), 2.2)
		if reflectivity > 0.03 {
			rd := reflect(view, h.Normal).Norm()
			ro := h.Point.Add(h.Normal.Scale(1e-3))
			reflected := r.cast(ro, rd, rngFunc, depth+1)
			color = color.Scale(1 - reflectivity).Add(reflected.Scale(reflectivity))
		}
	}
	if h.Fog > 0 {
		fog := h.FogColor
		if fog == (Vec3{}) {
			fog = r.Scene.environment(view)
		}
		color = color.Scale(1 - h.Fog).Add(fog.Scale(h.Fog))
	}
	return color
}

// toneMap applies a filmic-ish ACES approximation and gamma correction.
func toneMap(c Vec3) (r8, g8, b8 uint8, a uint8) {
	aces := func(x float64) float64 {
		return clampf((x*(2.51*x+0.03))/(x*(2.43*x+0.59)+0.14), 0, 1)
	}
	gamma := func(x float64) float64 { return powf(aces(x), 1/2.2) }
	return uint8(255 * gamma(c.X)), uint8(255 * gamma(c.Y)),
		uint8(255 * gamma(c.Z)), 255
}
