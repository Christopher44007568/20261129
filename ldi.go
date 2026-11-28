package ldi

import (
	"image"
	"image/color"
	"sort"
)

// Layer is one visible color/depth sample stored for a source-view pixel.
// Layers in an LDI are sorted from nearest to farthest. SourceLayer is the
// zero-based stack index at the source pixel that produced this sample.
type Layer struct {
	Color       color.RGBA
	Depth       float64
	SourceLayer int
}

// LDI is a layered depth image in row-major order. Each pixel contains zero
// or more layers, ordered front to back.
type LDI struct {
	Width  int
	Height int
	Pixels [][]Layer
}

func NewLDI(width, height int) *LDI {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	return &LDI{
		Width:  width,
		Height: height,
		Pixels: make([][]Layer, width*height),
	}
}

func (l *LDI) Valid() bool {
	return l != nil && l.Width > 0 && l.Height > 0 &&
		len(l.Pixels) == l.Width*l.Height
}

func (l *LDI) InBounds(x, y int) bool {
	return l != nil && x >= 0 && y >= 0 && x < l.Width && y < l.Height
}

func (l *LDI) Index(x, y int) int {
	return y*l.Width + x
}

func (l *LDI) At(x, y int) []Layer {
	if !l.InBounds(x, y) {
		return nil
	}
	return l.Pixels[l.Index(x, y)]
}

// AddLayer appends a sample and restores front-to-back ordering. The source
// pixel must already be in bounds.
func (l *LDI) AddLayer(x, y int, layer Layer) {
	i := l.Index(x, y)
	l.Pixels[i] = append(l.Pixels[i], layer)
	sort.SliceStable(l.Pixels[i], func(a, b int) bool {
		return l.Pixels[i][a].Depth < l.Pixels[i][b].Depth
	})
}

// FrontLayer returns the nearest stored layer and whether one exists.
func (l *LDI) FrontLayer(x, y int) (Layer, bool) {
	layers := l.At(x, y)
	if len(layers) == 0 {
		return Layer{}, false
	}
	return layers[0], true
}

// CompositeSource renders the source view by selecting the nearest layer at
// every source pixel. It is intentionally a separate path from reprojection so
// the original view can serve as a reference image.
func CompositeSource(l *LDI) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, l.Width, l.Height))
	for y := 0; y < l.Height; y++ {
		for x := 0; x < l.Width; x++ {
			if layer, ok := l.FrontLayer(x, y); ok {
				out.SetRGBA(x, y, layer.Color)
			}
		}
	}
	return out
}
