package palette

import (
	"fmt"
	"math"

	"routepalette/internal/colorlab"
)

type Symbol int

const (
	Circle Symbol = iota
	Triangle
	Square
	Diamond
)

type Category struct {
	ID      string
	Name    string
	Color   colorlab.RGB
	Width   float64
	Symbol  Symbol
	Pattern []float64
}

type Palette struct {
	Space      colorlab.Space
	Background colorlab.RGB
	Ink        colorlab.RGB
	Muted      colorlab.RGB
	Categories []Category
}

type spec struct {
	id, name string
	l, c, h  float64
	width    float64
	symbol   Symbol
	pattern  []float64
}

var specs = []spec{
	{"A", "CIVIC", 0.36, 0.14, 266, 6, Circle, nil},
	{"B", "HARBOR", 0.52, 0.11, 178, 9, Triangle, []float64{24, 12}},
	{"C", "ORCHARD", 0.67, 0.16, 38, 12, Square, []float64{3, 10}},
	{"D", "RIDGE", 0.81, 0.13, 84, 15, Diamond, []float64{17, 8, 3, 8}},
}

var cielchSpecs = []struct{ l, c, h float64 }{
	{30, 46, 266},
	{46, 34, 178},
	{61, 47, 38},
	{74, 52, 84},
}

func New(space colorlab.Space) Palette {
	p := Palette{
		Space:      space,
		Background: colorlab.RGB{R: 0.969, G: 0.957, B: 0.925},
		Ink:        colorlab.RGB{R: 0.075, G: 0.102, B: 0.133},
		Muted:      colorlab.RGB{R: 0.36, G: 0.39, B: 0.42},
	}
	for i, s := range specs {
		l, c, h := s.l, s.c, s.h
		if space == colorlab.CIELCH {
			l, c, h = cielchSpecs[i].l, cielchSpecs[i].c, cielchSpecs[i].h
		}
		p.Categories = append(p.Categories, Category{
			ID: s.id, Name: s.name, Color: colorlab.NewLCh(space, l, c, h),
			Width: s.width, Symbol: s.symbol, Pattern: s.pattern,
		})
	}
	return p
}

type PairMetric struct {
	A, B         string
	DeltaE       float64
	DeltaLStar   float64
	GrayContrast float64
}

func (p Palette) Metrics(kind colorlab.CVD) []PairMetric {
	var out []PairMetric
	for i := 0; i < len(p.Categories); i++ {
		for j := i + 1; j < len(p.Categories); j++ {
			ca := colorlab.Simulate(p.Categories[i].Color, kind)
			cb := colorlab.Simulate(p.Categories[j].Color, kind)
			la, lb := ca.Lab(), cb.Lab()
			out = append(out, PairMetric{
				A: p.Categories[i].ID, B: p.Categories[j].ID,
				DeltaE:       distanceLab(la, lb),
				DeltaLStar:   math.Abs(la.L - lb.L),
				GrayContrast: contrast(ca, cb),
			})
		}
	}
	return out
}

func (p Palette) MinDeltaE(kind colorlab.CVD) float64 {
	min := math.Inf(1)
	for _, m := range p.Metrics(kind) {
		if m.DeltaE < min {
			min = m.DeltaE
		}
	}
	return min
}

func (p Palette) MinDeltaLStar() float64 {
	min := math.Inf(1)
	for _, m := range p.Metrics(colorlab.Normal) {
		if m.DeltaLStar < min {
			min = m.DeltaLStar
		}
	}
	return min
}

func (p Palette) MinGrayContrast() float64 {
	min := math.Inf(1)
	for _, m := range p.Metrics(colorlab.Grayscale) {
		if m.GrayContrast < min {
			min = m.GrayContrast
		}
	}
	return min
}

func (p Palette) Validate() error {
	if p.MinDeltaLStar() < 12 {
		return fmt.Errorf("palette luminance steps are too close: minimum L* gap %.1f", p.MinDeltaLStar())
	}
	if p.MinGrayContrast() < 1.25 {
		return fmt.Errorf("palette collapses in grayscale: minimum contrast %.2f", p.MinGrayContrast())
	}
	return nil
}

func (c Category) ColorAt(kind colorlab.CVD) colorlab.RGB {
	return colorlab.Simulate(c.Color, kind)
}

func distanceLab(a, b colorlab.Lab) float64 {
	return math.Sqrt((a.L-b.L)*(a.L-b.L) + (a.A-b.A)*(a.A-b.A) + (a.B-b.B)*(a.B-b.B))
}

func contrast(a, b colorlab.RGB) float64 {
	x, y := a.Luminance(), b.Luminance()
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}
