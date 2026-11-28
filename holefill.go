package ldi

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

func classifyDirect(res *WarpResult) {
	for i := range res.Pixels {
		if !res.Pixels[i].Valid {
			continue
		}
		if res.Pixels[i].SourceLayer > 0 {
			res.Holes[i] = HolePixel{
				Class:       HoleSecondaryLayer,
				SourceLayer: res.Pixels[i].SourceLayer,
				SourceX:     res.Pixels[i].SourceX,
				SourceY:     res.Pixels[i].SourceY,
			}
		}
	}
}

// findExterior marks empty target pixels connected to the image border. This
// region is the newly visible outside of the source camera frustum, not an
// occlusion hole.
func findExterior(res *WarpResult) []bool {
	exterior := make([]bool, len(res.Pixels))
	queue := make([]int, 0, res.Width*2+res.Height*2)
	pushBorder := func(i int) {
		if !res.Pixels[i].Valid && !exterior[i] {
			exterior[i] = true
			queue = append(queue, i)
		}
	}
	for x := 0; x < res.Width; x++ {
		pushBorder(x)
		pushBorder((res.Height-1)*res.Width + x)
	}
	for y := 0; y < res.Height; y++ {
		pushBorder(y * res.Width)
		pushBorder(y*res.Width + res.Width - 1)
	}

	for head := 0; head < len(queue); head++ {
		i := queue[head]
		x, y := i%res.Width, i/res.Width
		if x > 0 {
			pushBorder(i - 1)
		}
		if x+1 < res.Width {
			pushBorder(i + 1)
		}
		if y > 0 {
			pushBorder(i - res.Width)
		}
		if y+1 < res.Height {
			pushBorder(i + res.Width)
		}
	}
	return exterior
}

func countTrue(values []bool) int {
	count := 0
	for _, value := range values {
		if value {
			count++
		}
	}
	return count
}

// fillEnclosedHoles performs a radius-limited nearest-neighbor fill on empty
// pixels enclosed by resolved samples. The source pixel, depth and LDI stack
// index are copied so the mask can identify the fill provenance.
func fillEnclosedHoles(res *WarpResult, maxRadius int, exterior []bool) {
	if maxRadius <= 0 {
		markUnresolvedInterior(res, exterior)
		return
	}

	dist := make([]int, len(res.Pixels))
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	queue := make([]int, 0, len(res.Pixels))
	for i := range res.Pixels {
		if res.Pixels[i].Valid {
			dist[i] = 0
			queue = append(queue, i)
		}
	}

	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if dist[i] >= maxRadius {
			continue
		}
		x, y := i%res.Width, i/res.Width
		visit := func(j int) {
			if res.Pixels[j].Valid || exterior[j] || dist[j] != math.MaxInt32 {
				return
			}
			dist[j] = dist[i] + 1
			res.Pixels[j] = res.Pixels[i]
			res.Pixels[j].Fallback = true
			res.Holes[j] = HolePixel{
				Class:       HoleFallback,
				SourceLayer: res.Pixels[i].SourceLayer,
				SourceX:     res.Pixels[i].SourceX,
				SourceY:     res.Pixels[i].SourceY,
			}
			queue = append(queue, j)
		}
		if x > 0 {
			visit(i - 1)
		}
		if x+1 < res.Width {
			visit(i + 1)
		}
		if y > 0 {
			visit(i - res.Width)
		}
		if y+1 < res.Height {
			visit(i + res.Width)
		}
	}

	markUnresolvedInterior(res, exterior)
}

func markUnresolvedInterior(res *WarpResult, exterior []bool) {
	for i := range res.Pixels {
		if !res.Pixels[i].Valid && !exterior[i] {
			res.Holes[i] = HolePixel{Class: HoleUnresolved, SourceLayer: -1}
		}
	}
}

// suppressSourceEdgeHoles removes secondary-layer pixels sampled from the
// outermost LDI row or column. Their projections form the new camera's frustum
// fringe, not disocclusions hidden behind foreground geometry.
func suppressSourceEdgeHoles(res *WarpResult, sourceWidth, sourceHeight int) {
	if res.Width == 0 || res.Height == 0 {
		return
	}
	edgeMargin := sourceWidth
	if sourceHeight < edgeMargin {
		edgeMargin = sourceHeight
	}
	edgeMargin /= 8
	if edgeMargin < 1 {
		edgeMargin = 1
	}
	if edgeMargin > 8 {
		edgeMargin = 8
	}
	remove := make([]bool, len(res.Holes))
	for i, hole := range res.Holes {
		if hole.Class != HoleSecondaryLayer && hole.Class != HoleFallback {
			continue
		}
		if hole.SourceX < edgeMargin || hole.SourceY < edgeMargin ||
			hole.SourceX >= sourceWidth-edgeMargin ||
			hole.SourceY >= sourceHeight-edgeMargin {
			remove[i] = true
		}
	}
	for i, shouldRemove := range remove {
		if shouldRemove {
			res.Holes[i] = HolePixel{Class: HoleNone, SourceLayer: -1}
		}
	}
}

func finishStats(res *WarpResult) {
	res.Stats.DirectPixels = 0
	res.Stats.HiddenLayerPixels = 0
	res.Stats.FallbackPixels = 0
	res.Stats.UnresolvedPixels = 0
	res.Stats.HoleLayerCounts = make(map[int]int)
	res.Stats.FallbackLayers = make(map[int]int)
	res.Stats.LayerPalette = make(map[int]string)

	for i, pixel := range res.Pixels {
		if pixel.Valid {
			if pixel.Fallback {
				res.Stats.FallbackPixels++
				res.Stats.FallbackLayers[pixel.SourceLayer]++
			} else {
				res.Stats.DirectPixels++
			}
		}
		hole := res.Holes[i]
		switch hole.Class {
		case HoleSecondaryLayer:
			res.Stats.HiddenLayerPixels++
		case HoleUnresolved:
			res.Stats.UnresolvedPixels++
		}
		if hole.Class == HoleSecondaryLayer || hole.Class == HoleFallback {
			res.Stats.HoleLayerCounts[hole.SourceLayer]++
			res.Stats.LayerPalette[hole.SourceLayer] = PaletteHex(hole.SourceLayer)
		}
	}
}

func TargetImage(res *WarpResult, background color.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, res.Width, res.Height))
	for y := 0; y < res.Height; y++ {
		for x := 0; x < res.Width; x++ {
			p := res.Pixel(x, y)
			if p.Valid {
				out.SetRGBA(x, y, p.Color)
			} else {
				out.SetRGBA(x, y, background)
			}
		}
	}
	return out
}

// HoleMaskImage paints filled and unresolved holes over a dark background.
// Source layer identity is encoded by hue; fallback pixels use a dimmed version
// of the same hue and unresolved holes are red.
func HoleMaskImage(res *WarpResult) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, res.Width, res.Height))
	background := color.NRGBA{R: 7, G: 10, B: 14, A: 255}
	for y := 0; y < res.Height; y++ {
		for x := 0; x < res.Width; x++ {
			hole := res.Hole(x, y)
			switch hole.Class {
			case HoleSecondaryLayer:
				c := PaletteColor(hole.SourceLayer)
				out.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255})
			case HoleFallback:
				c := PaletteColor(hole.SourceLayer)
				out.SetNRGBA(x, y, color.NRGBA{
					R: uint8((uint16(c.R) + uint16(background.R)) / 2),
					G: uint8((uint16(c.G) + uint16(background.G)) / 2),
					B: uint8((uint16(c.B) + uint16(background.B)) / 2),
					A: 255,
				})
			case HoleUnresolved:
				out.SetNRGBA(x, y, color.NRGBA{R: 255, G: 48, B: 48, A: 255})
			default:
				out.SetNRGBA(x, y, background)
			}
		}
	}
	return out
}

func PaletteColor(layer int) color.RGBA {
	if layer < 0 {
		return color.RGBA{R: 255, G: 48, B: 48, A: 255}
	}
	base := []color.RGBA{
		{R: 74, G: 162, B: 255, A: 255},
		{R: 52, G: 225, B: 139, A: 255},
		{R: 255, G: 176, B: 64, A: 255},
		{R: 225, G: 99, B: 242, A: 255},
		{R: 61, G: 220, B: 219, A: 255},
	}
	if layer < len(base) {
		return base[layer]
	}
	h := math.Mod(float64(layer)*137.508, 360) / 360
	return hsvColor(h, 0.72, 0.96)
}

func PaletteHex(layer int) string {
	c := PaletteColor(layer)
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func hsvColor(h, s, v float64) color.RGBA {
	i := int(h * 6)
	f := h*6 - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.RGBA{
		R: uint8(r*255 + 0.5),
		G: uint8(g*255 + 0.5),
		B: uint8(b*255 + 0.5),
		A: 255,
	}
}
