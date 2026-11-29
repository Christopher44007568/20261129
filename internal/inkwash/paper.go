package inkwash

import "math"

type paperSheet struct {
	w, h   int
	rgb    []float32
	absorb []float32
}

func newPaper(w, h int, seed uint64) *paperSheet {
	n := &noise{seed: seed}
	p := &paperSheet{w: w, h: h, rgb: make([]float32, w*h*3), absorb: make([]float32, w*h)}
	for y := 0; y < h; y++ {
		ny := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			nx := float64(x) / float64(w)
			i := y*w + x
			mottle := n.fbm(nx*7.5, ny*9.5, 5, 2.03, 0.53) - 0.5
			tooth := n.fbm(float64(x)*0.23, float64(y)*0.19, 3, 2.11, 0.54) - 0.5
			fiber := n.value(float64(x)*0.035+ny*41, float64(y)*0.72) - 0.5
			fiber2 := n.value(float64(x)*0.19, float64(y)*0.055+nx*67) - 0.5
			shade := mottle*0.020 + tooth*0.011 + fiber*0.007 + fiber2*0.004
			warm := 0.004 * math.Sin((nx*2.4+ny*1.7)*math.Pi)
			p.rgb[i*3] = float32(0.958 + shade + warm)
			p.rgb[i*3+1] = float32(0.948 + shade*0.93 + warm*0.55)
			p.rgb[i*3+2] = float32(0.918 + shade*0.82 - warm*0.25)
			abs := 0.83 + 0.24*n.fbm(nx*18.0+4.7, ny*22.0-2.1, 4, 2.05, 0.51)
			abs += 0.055*tooth + 0.025*fiber
			p.absorb[i] = float32(clamp01(abs))
		}
	}
	return p
}

func (p *paperSheet) rgbAt(i int) (float32, float32, float32) {
	return p.rgb[i*3], p.rgb[i*3+1], p.rgb[i*3+2]
}
