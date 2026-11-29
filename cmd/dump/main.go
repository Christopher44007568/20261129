package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"ferrous/sim"
)

func writeGray(path string, vals []float64, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(255 * clamp(vals[y*w+x]))
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeAlbedo(path string, s *sim.Surface, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			smp := s.SampleAt(x, y, 0)
			img.Set(x, y, color.RGBA{
				uint8(255 * clamp(smp.Albedo.R)),
				uint8(255 * clamp(smp.Albedo.G)),
				uint8(255 * clamp(smp.Albedo.B)), 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func main() {
	out := os.Args[1]
	s := sim.NewSurface(20261129)
	stages := map[int]string{20: "new", 95: "half", 230: "old"}
	for step := 1; step <= 230; step++ {
		s.Step()
		if name, ok := stages[step]; ok {
			rust := 0.0
			spalled := 0
			for i := range s.Rust {
				if !s.Seal[i] {
					rust += s.Rust[i]
					if s.Spalled[i] {
						spalled++
					}
				}
			}
			n := float64(s.W * s.H)
			fmt.Printf("step=%d meanRust=%.3f spalledCells=%d (%.2f%%)\n",
				step, rust/n, spalled, 100*float64(spalled)/n)
			if err := writeAlbedo(filepath.Join(out, "tex-"+name+".png"), s, s.W, s.H); err != nil {
				panic(err)
			}
		}
	}
	humid := make([]float64, len(s.Humid))
	copy(humid, s.Humid)
	moist := make([]float64, len(s.Moist))
	copy(moist, s.Moist)
	if err := writeGray(filepath.Join(out, "humid.png"), humid, s.W, s.H); err != nil {
		panic(err)
	}
	if err := writeGray(filepath.Join(out, "moist.png"), moist, s.W, s.H); err != nil {
		panic(err)
	}
}
