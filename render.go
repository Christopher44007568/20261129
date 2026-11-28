package main

import (
	"image"
	"math"
	"runtime"
	"sync"
)

type RenderOptions struct {
	Width          int
	Height         int
	Samples        int
	CameraYaw      float64
	CameraPitch    float64
	CameraDistance float64
	FOVDegrees     float64
	Rim            bool
	Background     bool
}

func defaultRenderOptions() RenderOptions {
	return RenderOptions{
		Width:          840,
		Height:         1024,
		Samples:        2,
		CameraYaw:      0,
		CameraPitch:    0.025,
		CameraDistance: 8.4,
		FOVDegrees:     36,
		Rim:            true,
		Background:     true,
	}
}

type Camera struct {
	Position Vec3
	Target   Vec3
	Right    Vec3
	Up       Vec3
	Forward  Vec3
	TanHalf  float64
	Aspect   float64
}

func newCamera(yaw, pitch, distance, fovDegrees float64, width, height int) Camera {
	target := V(0, 1.95, 0)
	cp, sp := math.Cos(pitch), math.Sin(pitch)
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	pos := target.Add(V(sy*cp, sp, cy*cp).Mul(distance))
	forward := target.Sub(pos).Normalize()
	right := forward.Cross(V(0, 1, 0)).Normalize()
	up := right.Cross(forward).Normalize()
	return Camera{
		Position: pos,
		Target:   target,
		Right:    right,
		Up:       up,
		Forward:  forward,
		TanHalf:  math.Tan(fovDegrees * math.Pi / 360),
		Aspect:   float64(width) / float64(height),
	}
}

func (c Camera) Ray(u, v float64) Vec3 {
	dir := c.Forward.
		Add(c.Right.Mul(u * c.TanHalf * c.Aspect)).
		Add(c.Up.Mul(v * c.TanHalf))
	return dir.Normalize()
}

func renderScene(scene Scene, opts RenderOptions) *image.RGBA {
	if opts.Width <= 0 || opts.Height <= 0 {
		panic("render: width and height must be positive")
	}
	if opts.Samples <= 0 {
		opts.Samples = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height))
	camera := newCamera(
		opts.CameraYaw,
		opts.CameraPitch,
		opts.CameraDistance,
		opts.FOVDegrees,
		opts.Width,
		opts.Height,
	)
	scene.Lights = rotateLightingY(scene.Lights, opts.CameraYaw)

	workers := runtime.GOMAXPROCS(0)
	if workers > opts.Height {
		workers = opts.Height
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for y := range jobs {
				renderRow(img, scene, camera, opts, y)
			}
		}()
	}
	for y := 0; y < opts.Height; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return img
}

func renderRow(img *image.RGBA, scene Scene, camera Camera, opts RenderOptions, y int) {
	invSamples := 1 / float64(opts.Samples)
	for x := 0; x < opts.Width; x++ {
		var sum Color
		for sy := range opts.Samples {
			for sx := range opts.Samples {
				u := 2*((float64(x)+(float64(sx)+0.5)*invSamples)/float64(opts.Width)) - 1
				v := 1 - 2*((float64(y)+(float64(sy)+0.5)*invSamples)/float64(opts.Height))
				sum = sum.Add(tracePixel(scene, camera, u, v, opts))
			}
		}
		count := float64(opts.Samples * opts.Samples)
		linear := sum.Mul(1 / count)
		mapped := toneMap(linear, scene.Lights.Exposure)
		r := uint8(math.Round(255 * toSRGB(mapped.R)))
		g := uint8(math.Round(255 * toSRGB(mapped.G)))
		b := uint8(math.Round(255 * toSRGB(mapped.B)))
		offset := y*img.Stride + x*4
		img.Pix[offset] = r
		img.Pix[offset+1] = g
		img.Pix[offset+2] = b
		img.Pix[offset+3] = 255
	}
}

func tracePixel(scene Scene, camera Camera, u, v float64, opts RenderOptions) Color {
	dir := camera.Ray(u, v)
	hit, ok := intersectScene(scene.Shapes, camera.Position, dir)
	if !ok {
		if !opts.Background {
			return Color{}
		}
		return backgroundColor(u, v, opts.CameraYaw, scene.Lights.Backlight)
	}
	surface := shadeSurface(
		hit.Point,
		hit.Normal,
		hit.Material,
		camera.Position,
		scene.Lights,
		opts.Rim,
	)
	return surface.Final
}
