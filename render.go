package hatchlab

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

type RenderOptions struct {
	Width, Height int
	Samples       int
}

type palette struct {
	paper    Vec3
	shade    Vec3
	ink      Vec3
	bgTop    Vec3
	bgBottom Vec3
}

var defaultPalette = palette{
	paper:    V(0.972, 0.953, 0.908),
	shade:    V(0.82, 0.795, 0.728),
	ink:      V(0.105, 0.095, 0.085),
	bgTop:    V(0.933, 0.914, 0.867),
	bgBottom: V(0.852, 0.832, 0.780),
}

func Trace(scene Scene, ray Ray) (Hit, bool) {
	const maxT = 20.0
	t := 0.0002
	for i := 0; i < 220; i++ {
		p := ray.O.Add(ray.D.Mul(t))
		d := scene.SDF(p)
		if d < 0.00045 {
			n := scene.Normal(p)
			return Hit{T: t, P: p, N: n}, true
		}
		if t > maxT {
			break
		}
		step := math.Max(d*0.72, 0.00035)
		t += step
	}
	return Hit{}, false
}

func shadeSample(scene Scene, cam Camera, px, py float64, centerDX, centerDY Vec3) Vec3 {
	ray := cam.RayAt(px, py)
	hit, ok := Trace(scene, ray)
	if !ok {
		return sky(px, py, cam)
	}
	view := ray.D.Mul(-1)
	dark := scene.Darkness(hit.P, hit.N, view)
	dpdx, dpdy := SurfaceFootprints(ray, hit.T, hit.N, centerDX, centerDY)
	hs := SampleHatch(scene.Frame(hit.P), hit.P, dpdx, dpdy, scene.Style(), dark)

	pal := defaultPalette
	paper := pal.paper.Lerp(pal.shade, 0.34*dark)
	fresnel := math.Pow(1-math.Abs(hit.N.Dot(view)), 3.0)
	paper = paper.Mul(1 - 0.13*fresnel)
	return paper.Lerp(pal.ink, hs.Coverage)
}

func sky(px, py float64, cam Camera) Vec3 {
	pal := defaultPalette
	y := py / float64(cam.Height)
	bg := pal.bgTop.Lerp(pal.bgBottom, smoothstep(0, 1, y))
	dx := 2*px/float64(cam.Width) - 1
	dy := 2*py/float64(cam.Height) - 1
	vignette := 1 - 0.10*(dx*dx+dy*dy)
	return bg.Mul(vignette)
}

func Render(scene Scene, opts RenderOptions) *image.RGBA {
	if opts.Width <= 0 {
		opts.Width = 900
	}
	if opts.Height <= 0 {
		opts.Height = 720
	}
	if opts.Samples <= 0 {
		opts.Samples = 2
	}
	cam := scene.Camera()
	cam.Width, cam.Height = opts.Width, opts.Height
	img := image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height))

	workers := runtime.GOMAXPROCS(0)
	if workers > opts.Height {
		workers = opts.Height
	}
	rows := make(chan int, opts.Height)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := 0; x < opts.Width; x++ {
					camX := float64(x) + 0.5
					camY := float64(y) + 0.5
					ddx, ddy := cam.DirectionDerivatives(camX, camY)
					var sum Vec3
					for sy := 0; sy < opts.Samples; sy++ {
						for sx := 0; sx < opts.Samples; sx++ {
							px := float64(x) + (float64(sx)+0.5)/float64(opts.Samples)
							py := float64(y) + (float64(sy)+0.5)/float64(opts.Samples)
							sum = sum.Add(shadeSample(scene, cam, px, py, ddx, ddy))
						}
					}
					n := float64(opts.Samples * opts.Samples)
					c := sum.Mul(1 / n)
					img.SetRGBA(x, y, color.RGBA{
						R: toByte(c.X),
						G: toByte(c.Y),
						B: toByte(c.Z),
						A: 255,
					})
				}
			}
		}()
	}
	for y := 0; y < opts.Height; y++ {
		rows <- y
	}
	close(rows)
	wg.Wait()
	return img
}

func toByte(x float64) uint8 {
	return uint8(math.Round(255 * clamp(x, 0, 1)))
}
