package main

import (
	"image"
	"sort"
)

type Scenario struct {
	Name      string
	TextColor rgb
	Lines     []string
	Origin    image.Point
}

type RenderResult struct {
	Image         *image.RGBA
	PlateRect     image.Rectangle
	PlateAlpha    float64
	PlateCoverage float64
	FillRatios    []float64
	EdgeRatios    []float64
	RawRatios     []float64
	TextPixels    int
	EdgePixels    int
}

var (
	strokeInk   = rgb{0, 0, 0}
	strokePaper = rgb{255, 255, 255}
)

// RenderScenario composites plate, adaptive stroke and text over the scene.
func RenderScenario(bg *image.RGBA, sc Scenario, scale, lineGap int) *RenderResult {
	img := cloneImage(bg)

	textMask := RenderTextMask(sc.Lines, scale, lineGap)
	strokeRadius := scale / 2
	strokeOuter := Dilate(textMask, strokeRadius)
	edgeMask := SubtractMask(strokeOuter, textMask)

	plateRect := image.Rect(
		sc.Origin.X-platePadding,
		sc.Origin.Y-platePadding,
		sc.Origin.X+textMask.W+platePadding,
		sc.Origin.Y+textMask.H+platePadding,
	)
	plateColor := adaptivePlateColor(sc.TextColor)
	alpha := plateAlpha(bg, plateRect, plateColor, sc.TextColor)

	// 1. Semi-transparent rounded backing plate.
	plateMask := RoundedRectMask(plateRect, plateRadius, plateFeather)
	compositeMask(img, plateRect.Min, plateMask, plateColor, alpha)
	plateOnly := cloneImage(img)

	// 2. Adaptive stroke: pick one coherent outline ink (black or white) from
	//    the actual plate backdrop, using the worst-case contrast across every
	//    edge pixel. This stays data-driven to the background while avoiding
	//    speckle flips that break glyph shapes on checker/stripe detail.
	strokeInkChoice := chooseStrokeInk(plateOnly, sc.Origin, edgeMask)
	compositeAdaptiveStroke(img, sc.Origin, edgeMask, strokeInkChoice)

	// 3. Crisp glyph fill on top of the stroke.
	compositeMask(img, sc.Origin, textMask, sc.TextColor, 1)

	fillRatios := measureRatios(img, plateOnly, sc.Origin, textMask)
	edgeRatios := measureRatios(img, plateOnly, sc.Origin, edgeMask)
	rawRatios := measureRaw(bg, sc.Origin, textMask, sc.TextColor)

	return &RenderResult{
		Image:         img,
		PlateRect:     plateRect,
		PlateAlpha:    alpha,
		PlateCoverage: float64(plateArea(plateMask)) / float64(CanvasWidth*CanvasHeight),
		FillRatios:    fillRatios,
		EdgeRatios:    edgeRatios,
		RawRatios:     rawRatios,
		TextPixels:    CountCoverage(textMask),
		EdgePixels:    CountCoverage(edgeMask),
	}
}

func adaptivePlateColor(text rgb) rgb {
	lum := RelativeLuminance(text.r, text.g, text.b)
	if lum >= 0.18 {
		return rgb{12, 14, 20}
	}
	return rgb{244, 244, 240}
}

func compositeMask(dst *image.RGBA, origin image.Point, mask *Mask, ink rgb, alpha float64) {
	for y := 0; y < mask.H; y++ {
		for x := 0; x < mask.W; x++ {
			cov := mask.Alpha[y*mask.W+x]
			if cov == 0 {
				continue
			}
			px, py := origin.X+x, origin.Y+y
			if !imageInBounds(dst, px, py) {
				continue
			}
			blendPixel(dst, px, py, ink, alpha*float64(cov)/255.0)
		}
	}
}

func chooseStrokeInk(backdrop *image.RGBA, origin image.Point, edge *Mask) rgb {
	worstBlack, worstWhite := 99.0, 99.0
	for y := 0; y < edge.H; y++ {
		for x := 0; x < edge.W; x++ {
			if edge.Alpha[y*edge.W+x] == 0 {
				continue
			}
			px, py := origin.X+x, origin.Y+y
			if !imageInBounds(backdrop, px, py) {
				continue
			}
			bg := pixelRGB(backdrop, px, py)
			if r := ContrastRatio(opaque(bg), opaque(strokeInk)); r < worstBlack {
				worstBlack = r
			}
			if r := ContrastRatio(opaque(bg), opaque(strokePaper)); r < worstWhite {
				worstWhite = r
			}
		}
	}
	if worstWhite >= worstBlack {
		return strokePaper
	}
	return strokeInk
}

func compositeAdaptiveStroke(dst *image.RGBA, origin image.Point, edge *Mask, ink rgb) {
	for y := 0; y < edge.H; y++ {
		for x := 0; x < edge.W; x++ {
			if edge.Alpha[y*edge.W+x] == 0 {
				continue
			}
			px, py := origin.X+x, origin.Y+y
			if !imageInBounds(dst, px, py) {
				continue
			}
			blendPixel(dst, px, py, ink, 1)
		}
	}
}

func blendPixel(dst *image.RGBA, x, y int, ink rgb, alpha float64) {
	bg := pixelRGB(dst, x, y)
	out := blend(bg, ink, alpha)
	i := dst.PixOffset(x, y)
	dst.Pix[i+0], dst.Pix[i+1], dst.Pix[i+2] = out.r, out.g, out.b
	dst.Pix[i+3] = 255
}

func measureRatios(dst, backdrop *image.RGBA, origin image.Point, mask *Mask) []float64 {
	ratios := make([]float64, 0, CountCoverage(mask))
	for y := 0; y < mask.H; y++ {
		for x := 0; x < mask.W; x++ {
			if mask.Alpha[y*mask.W+x] == 0 {
				continue
			}
			px, py := origin.X+x, origin.Y+y
			if !imageInBounds(dst, px, py) || !imageInBounds(backdrop, px, py) {
				continue
			}
			ink := pixelRGB(dst, px, py)
			bg := pixelRGB(backdrop, px, py)
			ratios = append(ratios, ContrastRatio(opaque(ink), opaque(bg)))
		}
	}
	return ratios
}

func measureRaw(raw *image.RGBA, origin image.Point, mask *Mask, text rgb) []float64 {
	ratios := make([]float64, 0, CountCoverage(mask))
	for y := 0; y < mask.H; y++ {
		for x := 0; x < mask.W; x++ {
			if mask.Alpha[y*mask.W+x] == 0 {
				continue
			}
			px, py := origin.X+x, origin.Y+y
			if !imageInBounds(raw, px, py) {
				continue
			}
			bg := pixelRGB(raw, px, py)
			ratios = append(ratios, ContrastRatio(opaque(text), opaque(bg)))
		}
	}
	return ratios
}

func plateArea(mask *Mask) int {
	area := 0
	for _, a := range mask.Alpha {
		area += int(a)
	}
	return area / 255
}

func imageInBounds(img *image.RGBA, x, y int) bool {
	return x >= 0 && y >= 0 && x < CanvasWidth && y < CanvasHeight
}

func cloneImage(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Rect)
	copy(dst.Pix, src.Pix)
	return dst
}
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}

func worstContrast(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return percentile(values, 0)
}

func medianContrast(values []float64) float64 { return percentile(values, 0.5) }
