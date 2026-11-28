package ldi

import (
	"image/color"
	"math"
)

type WarpConfig struct {
	SplatRadius    int
	MaxFillRadius  int
	FillEnclosed   bool
	BackgroundRGBA color.RGBA
}

func DefaultWarpConfig() WarpConfig {
	return WarpConfig{
		SplatRadius:    1,
		MaxFillRadius:  32,
		FillEnclosed:   true,
		BackgroundRGBA: color.RGBA{R: 13, G: 17, B: 23, A: 255},
	}
}

type PixelSource struct {
	Color       color.RGBA
	Depth       float64
	SourceLayer int
	SourceX     int
	SourceY     int
	Valid       bool
	Fallback    bool
}

type HoleClass uint8

const (
	HoleNone HoleClass = iota
	HoleSecondaryLayer
	HoleFallback
	HoleUnresolved
)

type HolePixel struct {
	Class       HoleClass
	SourceLayer int
	SourceX     int
	SourceY     int
}

type WarpStats struct {
	TargetPixels      int            `json:"target_pixels"`
	DirectPixels      int            `json:"direct_pixels"`
	HiddenLayerPixels int            `json:"hidden_layer_pixels"`
	FallbackPixels    int            `json:"fallback_pixels"`
	UnresolvedPixels  int            `json:"unresolved_pixels"`
	ExteriorPixels    int            `json:"exterior_pixels"`
	HoleLayerCounts   map[int]int    `json:"hole_layer_counts"`
	FallbackLayers    map[int]int    `json:"fallback_layer_counts"`
	LayerPalette      map[int]string `json:"layer_palette"`
}

type WarpResult struct {
	Width  int
	Height int
	Pixels []PixelSource
	Holes  []HolePixel
	Stats  WarpStats
}

func (r *WarpResult) Pixel(x, y int) PixelSource {
	return r.Pixels[y*r.Width+x]
}

func (r *WarpResult) Hole(x, y int) HolePixel {
	return r.Holes[y*r.Width+x]
}

// WarpLDI forward-projects every stored layer and resolves visibility with a
// camera-space Z-buffer. Deeper samples can never replace a nearer foreground
// sample. A pixel ultimately owned by a stack index greater than zero is a
// disocclusion recovered from a hidden source layer.
func WarpLDI(src *LDI, sourceCam, targetCam Camera, cfg WarpConfig) *WarpResult {
	if cfg.SplatRadius < 0 {
		cfg.SplatRadius = 0
	}
	radius := cfg.SplatRadius
	if radius == 0 {
		radius = 1
	}

	res := &WarpResult{
		Width:  targetCam.Width,
		Height: targetCam.Height,
		Pixels: make([]PixelSource, targetCam.Width*targetCam.Height),
		Holes:  make([]HolePixel, targetCam.Width*targetCam.Height),
		Stats: WarpStats{
			TargetPixels:    targetCam.Width * targetCam.Height,
			HoleLayerCounts: make(map[int]int),
			FallbackLayers:  make(map[int]int),
			LayerPalette:    make(map[int]string),
		},
	}
	for i := range res.Holes {
		res.Holes[i].SourceLayer = -1
	}

	for sy := 0; sy < src.Height; sy++ {
		for sx := 0; sx < src.Width; sx++ {
			for _, layer := range src.Pixels[src.Index(sx, sy)] {
				sourceDepth := layer.Depth
				world := sourceCam.Unproject(float64(sx)+0.5, float64(sy)+0.5, sourceDepth)
				px, py, depth, ok := targetCam.Project(world)
				if !ok {
					continue
				}
				pad := splatPadding(src, sourceCam, targetCam, float64(sx)+0.5, float64(sy)+0.5, sourceDepth, radius)
				cx := int(math.Floor(px))
				cy := int(math.Floor(py))
				for ty := cy - pad; ty <= cy+pad; ty++ {
					for tx := cx - pad; tx <= cx+pad; tx++ {
						if tx < 0 || ty < 0 || tx >= targetCam.Width || ty >= targetCam.Height {
							continue
						}
						if pad > 1 {
							dx := float64(tx) + 0.5 - px
							dy := float64(ty) + 0.5 - py
							if dx*dx+dy*dy > float64(pad*pad) {
								continue
							}
						}
						ci := ty*targetCam.Width + tx
						if depthLess(depth, layer.SourceLayer, res.Pixels[ci]) {
							res.Pixels[ci] = PixelSource{
								Color:       layer.Color,
								Depth:       depth,
								SourceLayer: layer.SourceLayer,
								SourceX:     sx,
								SourceY:     sy,
								Valid:       true,
							}
						}
					}
				}
			}
		}
	}

	classifyDirect(res)
	exterior := findExterior(res)
	res.Stats.ExteriorPixels = countTrue(exterior)
	if cfg.FillEnclosed {
		fillEnclosedHoles(res, cfg.MaxFillRadius, exterior)
	} else {
		markUnresolvedInterior(res, exterior)
	}
	suppressSourceEdgeHoles(res, src.Width, src.Height)
	finishStats(res)
	return res
}

func depthLess(depth float64, sourceLayer int, current PixelSource) bool {
	if !current.Valid {
		return true
	}
	eps := math.Max(1e-6, math.Abs(current.Depth)*1e-9)
	if depth < current.Depth-eps {
		return true
	}
	if math.Abs(depth-current.Depth) <= eps {
		return sourceLayer < current.SourceLayer
	}
	return false
}

// splatPadding grows the projected footprint when source pixels become larger
// in the target camera. It is capped to keep one bad projection from painting
// a large region.
func splatPadding(src *LDI, sourceCam, targetCam Camera, px, py, depth float64, base int) int {
	p := sourceCam.Unproject(px, py, depth)
	x1, y1, _, ok1 := targetCam.Project(p)
	if !ok1 {
		return base
	}

	rx := px + 1
	ry := py + 1
	if rx > float64(src.Width)-0.5 {
		rx = px - 1
	}
	if ry > float64(src.Height)-0.5 {
		ry = py - 1
	}
	q := sourceCam.Unproject(rx, py, depth)
	r := sourceCam.Unproject(px, ry, depth)
	x2, y2, _, ok2 := targetCam.Project(q)
	x3, y3, _, ok3 := targetCam.Project(r)
	if !ok2 && !ok3 {
		return base
	}

	footprint := 0.0
	if ok2 {
		footprint = math.Max(footprint, math.Hypot(x2-x1, y2-y1))
	}
	if ok3 {
		footprint = math.Max(footprint, math.Hypot(x3-x1, y3-y1))
	}
	pad := int(math.Ceil(footprint * 0.75))
	if pad < base {
		pad = base
	}
	if pad > 3 {
		pad = 3
	}
	return pad
}
