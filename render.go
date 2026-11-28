package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"sync"
)

type View struct {
	Width   int
	Height  int
	Scale   float64
	CenterU float64
	CenterV float64
	SS      int
}

type Frame struct {
	Width  int
	Height int
	RGB    []float32
	Mask   []float32
	Cover  []float32
	Heat   []float32
}

func RenderFrame(shader *Shader, view View, specOnly bool) *Frame {
	frame := &Frame{
		Width:  view.Width,
		Height: view.Height,
		RGB:    make([]float32, view.Width*view.Height*3),
		Mask:   make([]float32, view.Width*view.Height),
		Cover:  make([]float32, view.Width*view.Height),
		Heat:   make([]float32, view.Width*view.Height),
	}
	ss := view.SS
	if ss < 1 {
		ss = 1
	}
	jobs := make(chan int, view.Height)
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	if workers > view.Height {
		workers = view.Height
	}
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for py := range jobs {
				for px := 0; px < view.Width; px++ {
					var col, spec Vec3
					var mask, cover, heat float64
					for sy := 0; sy < ss; sy++ {
						for sx := 0; sx < ss; sx++ {
							fx := float64(px) + (float64(sx)+0.5)/float64(ss)
							fy := float64(py) + (float64(sy)+0.5)/float64(ss)
							u := view.CenterU + (fx-float64(view.Width)*0.5)/view.Scale
							v := view.CenterV + (float64(view.Height)*0.5-fy)/view.Scale
							pixel := py*view.Width + px
							s := shader.Trace(u, v, pixel, specOnly)
							if specOnly {
								spec = spec.Add(s.Specular)
							} else {
								col = col.Add(s.Color)
							}
							mask += s.Mask
							cover += s.Cover
							heat += s.Heat
						}
					}
					inv := 1 / float64(ss*ss)
					idx := py*view.Width + px
					if specOnly {
						if cover > 0 {
							spec = spec.Mul(1 / cover)
						}
						frame.RGB[idx*3+0] = float32(spec.X)
						frame.RGB[idx*3+1] = float32(spec.Y)
						frame.RGB[idx*3+2] = float32(spec.Z)
					} else {
						frame.RGB[idx*3+0] = float32(col.X * inv)
						frame.RGB[idx*3+1] = float32(col.Y * inv)
						frame.RGB[idx*3+2] = float32(col.Z * inv)
					}
					frame.Mask[idx] = float32(mask * inv)
					frame.Cover[idx] = float32(cover * inv)
					frame.Heat[idx] = float32(heat * inv)
				}
			}
		}()
	}
	for y := 0; y < view.Height; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return frame
}

func FullView(width, height, ss int, profile *Profile) View {
	scale := float64(height) / 2.55
	return View{
		Width:   width,
		Height:  height,
		Scale:   scale,
		CenterU: 0,
		CenterV: profile.Height * math.Cos(cameraElevation) * 0.5,
		SS:      ss,
	}
}

type ZoomTarget struct {
	PixelX int
	PixelY int
	U      float64
	V      float64
	Score  float64
}

func FindZoomTarget(frame *Frame, view View) ZoomTarget {
	best := ZoomTarget{PixelX: frame.Width / 2, PixelY: frame.Height / 2}
	x0, x1 := frame.Width*28/100, frame.Width*72/100
	y0, y1 := frame.Height*30/100, frame.Height*82/100
	const radius = 4
	const step = 3
	for py := y0; py < y1; py += step {
		for px := x0; px < x1; px += step {
			if frame.Cover[py*frame.Width+px] < 0.98 {
				continue
			}
			var score float64
			for yy := py - radius; yy <= py+radius; yy += 2 {
				for xx := px - radius; xx <= px+radius; xx += 2 {
					score += float64(frame.Heat[yy*frame.Width+xx])
				}
			}
			if score > best.Score {
				best = ZoomTarget{PixelX: px, PixelY: py, Score: score}
			}
		}
	}
	best.U = view.CenterU + (float64(best.PixelX)-float64(frame.Width)*0.5)/view.Scale
	best.V = view.CenterV + (float64(frame.Height)*0.5-float64(best.PixelY))/view.Scale
	return best
}

func ZoomView(frame *Frame, full View, target ZoomTarget, size, ss int) View {
	cropPixels := math.Min(float64(frame.Width), float64(frame.Height)) * 0.285
	cropWorld := cropPixels / full.Scale
	scale := float64(size) / cropWorld
	return View{
		Width:   size,
		Height:  size,
		Scale:   scale,
		CenterU: target.U,
		CenterV: target.V,
		SS:      ss,
	}
}

func writeColorPNG(path string, frame *Frame) error {
	img := image.NewRGBA(image.Rect(0, 0, frame.Width, frame.Height))
	for y := 0; y < frame.Height; y++ {
		for x := 0; x < frame.Width; x++ {
			i := y*frame.Width + x
			linear := Vec3{
				X: float64(frame.RGB[i*3+0]),
				Y: float64(frame.RGB[i*3+1]),
				Z: float64(frame.RGB[i*3+2]),
			}
			mapped := toneMap(linear)
			img.SetRGBA(x, y, color.RGBA{
				R: byte(math.Round(srgbEncode(mapped.X) * 255)),
				G: byte(math.Round(srgbEncode(mapped.Y) * 255)),
				B: byte(math.Round(srgbEncode(mapped.Z) * 255)),
				A: 255,
			})
		}
	}
	return savePNG(path, img)
}

func writeSpecularPNG(path string, frame *Frame) error {
	img := image.NewNRGBA(image.Rect(0, 0, frame.Width, frame.Height))
	for y := 0; y < frame.Height; y++ {
		for x := 0; x < frame.Width; x++ {
			i := y*frame.Width + x
			alpha := clamp(float64(frame.Cover[i]), 0, 1)
			linear := Vec3{
				X: float64(frame.RGB[i*3+0]),
				Y: float64(frame.RGB[i*3+1]),
				Z: float64(frame.RGB[i*3+2]),
			}
			mapped := toneMap(linear)
			img.SetNRGBA(x, y, color.NRGBA{
				R: byte(math.Round(srgbEncode(mapped.X) * 255)),
				G: byte(math.Round(srgbEncode(mapped.Y) * 255)),
				B: byte(math.Round(srgbEncode(mapped.Z) * 255)),
				A: byte(math.Round(alpha * 255)),
			})
		}
	}
	return savePNG(path, img)
}

func writeMaskPNG(path string, frame *Frame) error {
	img := image.NewGray(image.Rect(0, 0, frame.Width, frame.Height))
	for y := 0; y < frame.Height; y++ {
		for x := 0; x < frame.Width; x++ {
			i := y*frame.Width + x
			v := clamp(float64(frame.Mask[i])*1.18, 0, 1)
			img.SetGray(x, y, color.Gray{Y: byte(math.Round(v * 255))})
		}
	}
	return savePNG(path, img)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}
