package render

import (
	"math"
	"sync"

	"fabricball/internal/vec3"
	"fabricball/internal/weave"
)

type Camera struct {
	Center vec3.V
	Right  vec3.V
	Up     vec3.V
	Front  vec3.V
	Size   float64
}

type Renderer struct {
	Width   int
	Height  int
	Samples int
	Camera  Camera
	Sphere  Sphere
	Ground  Plane
	Light   Light
}

func NewRenderer(size int, yaw, pitch float64) Renderer {
	front := rotateView(vec3.New(0, 0, 1), yaw, pitch)
	right := vec3.Normalize(vec3.Cross(front, vec3.New(0, 1, 0)))
	up := vec3.Normalize(vec3.Cross(right, front))
	return Renderer{
		Width:   size,
		Height:  size,
		Samples: 4,
		Camera: Camera{
			Center: vec3.Scale(front, -4.2),
			Right:  right,
			Up:     up,
			Front:  front,
			Size:   3.35,
		},
		Sphere: Sphere{Center: vec3.New(0, 0.18, 0), Radius: 1.05},
		Ground: Plane{Point: vec3.New(0, -1.18, 0), Normal: vec3.New(0, 1, 0)},
		Light: Light{
			Direction: vec3.Normalize(vec3.New(-0.45, 0.82, 0.62)),
			Color:     vec3.New(1.0, 0.96, 0.90),
			Intensity: 1.55,
		},
	}
}

func rotateView(v vec3.V, yaw, pitch float64) vec3.V {
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	cp, sp := math.Cos(pitch), math.Sin(pitch)
	yawed := vec3.New(cy*v.X+sy*v.Z, 0, -sy*v.X+cy*v.Z)
	return vec3.Normalize(vec3.Add(
		vec3.Scale(yawed, cp),
		vec3.New(0, sp, 0),
	))
}

func (r Renderer) rayFor(px, py, sx, sy float64) Ray {
	nx := ((px + sx) / float64(r.Width) * 2) - 1
	ny := 1 - ((py + sy) / float64(r.Height) * 2)
	pixel := vec3.Add(
		r.Camera.Center,
		vec3.Add(
			vec3.Scale(r.Camera.Right, nx*r.Camera.Size*0.5),
			vec3.Scale(r.Camera.Up, ny*r.Camera.Size*0.5),
		),
	)
	return Ray{Origin: pixel, Direction: r.Camera.Front}
}

// Render produces a linear RGB image packed as width*height vec3 values.
func (r Renderer) Render(material weave.Params) []vec3.V {
	img := make([]vec3.V, r.Width*r.Height)
	jitter := [4][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}}

	var wg sync.WaitGroup
	rowQueue := make(chan int, r.Height)
	workers := runtimeWorkers()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rowQueue {
				for x := 0; x < r.Width; x++ {
					var acc vec3.V
					for s := 0; s < r.Samples; s++ {
						ray := r.rayFor(float64(x), float64(y), jitter[s][0], jitter[s][1])
						acc = vec3.Add(acc, r.trace(ray, material))
					}
					img[y*r.Width+x] = toneMap(vec3.Scale(acc, 1/float64(r.Samples)))
				}
			}
		}()
	}
	for y := 0; y < r.Height; y++ {
		rowQueue <- y
	}
	close(rowQueue)
	wg.Wait()
	return img
}
