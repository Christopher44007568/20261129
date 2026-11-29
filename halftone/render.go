package halftone

import (
	"image"
	"math"
)

// Render rasterizes the given surfaces into an image of the given pixel size.
// The same physical scene rendered at different PixelsPerMM keeps exactly the
// same physical screen frequency; only the raster resolution changes.
func (r *Renderer) Render(width, height int, surfaces []Surface) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	n := r.Samples
	if n < 1 {
		n = 1
	}
	step := 1.0 / float64(n)
	mmPerPixel := 1.0 / r.PixelsPerMM

	for py := 0; py < height; py++ {
		for px := 0; px < width; px++ {
			c := r.Paper
			for si := range surfaces {
				surf := &surfaces[si]
				ink, coverage := r.evaluate(surf, px, py, step, n, mmPerPixel)
				if coverage == 0 {
					continue
				}
				c = blendPaper(c, ink, coverage)
			}
			img.SetNRGBA(px, py, c.ToNRGBA())
		}
	}
	return img
}

func (r *Renderer) evaluate(surf *Surface, px, py int, step float64, n int, mmPerPixel float64) (RGBA, float64) {
	return r.evaluateAt(surf, px, py, step, n, mmPerPixel, 0, 0)
}

// RenderWindow rasterizes a rectangular window of world-space millimetres.
// The same physical window can be rendered at any resolution; the screen
// pitch stays fixed in millimetres and only raster detail changes.
func (r *Renderer) RenderWindow(originX, originY, widthMM, heightMM float64, surfaces []Surface) *image.NRGBA {
	width := int(math.Ceil(widthMM*r.PixelsPerMM)) + 1
	height := int(math.Ceil(heightMM*r.PixelsPerMM)) + 1
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	n := r.Samples
	if n < 1 {
		n = 1
	}
	step := 1.0 / float64(n)
	mmPerPixel := 1.0 / r.PixelsPerMM

	for py := 0; py < height; py++ {
		for px := 0; px < width; px++ {
			c := r.Paper
			for si := range surfaces {
				surf := &surfaces[si]
				ink, coverage := r.evaluateAt(surf, px, py, step, n, mmPerPixel, originX, originY)
				if coverage == 0 {
					continue
				}
				c = blendPaper(c, ink, coverage)
			}
			img.SetNRGBA(px, py, c.ToNRGBA())
		}
	}
	return img
}

func (r *Renderer) evaluateAt(surf *Surface, px, py int, step float64, n int, mmPerPixel, originX, originY float64) (RGBA, float64) {
	inkSum := 0.0
	count := 0
	for iy := 0; iy < n; iy++ {
		wy := originY + (float64(py)+(float64(iy)+0.5)*step)*mmPerPixel
		for ix := 0; ix < n; ix++ {
			wx := originX + (float64(px)+(float64(ix)+0.5)*step)*mmPerPixel
			lx, ly := surf.Transform.ToLocal(wx, wy)
			tone, ok := surf.Field(lx, ly)
			if !ok {
				continue
			}
			count++
			tone = applyGain(tone, surf.DotGain)
			inkSum += surf.Screen.inkFraction(lx, ly, tone)
		}
	}
	if count == 0 {
		return surf.Ink, 0
	}
	return surf.Ink, inkSum / float64(count)
}

// NaiveRenderer deliberately evaluates the screen in screen/pixel space.
// It exists only to demonstrate the failure mode: changing the zoom changes
// the apparent physical frequency, and rotating an object leaves the dots
// pinned to the display like fixed noise.
type NaiveRenderer struct {
	Paper       RGBA
	PixelsPerMM float64
	Samples     int
	Spacing     float64 // dot pitch in pixels (constant regardless of zoom)
	Angle       float64
	cos         float64
	sin         float64
}

// NewNaiveRenderer builds the intentionally incorrect reference renderer.
func NewNaiveRenderer(paper RGBA, pixelsPerMM, spacing, angleDegrees float64, samples int) *NaiveRenderer {
	r := angleDegrees * math.Pi / 180
	return &NaiveRenderer{
		Paper:       paper,
		PixelsPerMM: pixelsPerMM,
		Samples:     samples,
		Spacing:     spacing,
		Angle:       r,
		cos:         math.Cos(r),
		sin:         math.Sin(r),
	}
}

// RenderNaive draws one surface's tone field with a screen locked to pixels.
func (r *NaiveRenderer) RenderNaive(width, height int, tr Transform, field ToneField) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	n := r.Samples
	if n < 1 {
		n = 1
	}
	step := 1.0 / float64(n)
	mmPerPixel := 1.0 / r.PixelsPerMM

	for py := 0; py < height; py++ {
		for px := 0; px < width; px++ {
			inkSum := 0.0
			count := 0
			for iy := 0; iy < n; iy++ {
				sy := float64(py) + (float64(iy)+0.5)*step
				wy := sy * mmPerPixel
				for ix := 0; ix < n; ix++ {
					sx := float64(px) + (float64(ix)+0.5)*step
					wx := sx * mmPerPixel
					lx, ly := tr.ToLocal(wx, wy)
					tone, ok := field(lx, ly)
					if !ok {
						continue
					}
					count++
					u := r.cos*sx - r.sin*sy
					v := r.sin*sx + r.cos*sy
					fu := u/r.Spacing - math.Floor(u/r.Spacing)
					fv := v/r.Spacing - math.Floor(v/r.Spacing)
					dcx := fu - 0.5
					dcy := fv - 0.5
					centerDist := math.Hypot(dcx, dcy)
					if tone <= 0.5 {
						if centerDist < math.Sqrt(tone/math.Pi) {
							inkSum++
						}
						continue
					}
					dx := math.Min(fu, 1-fu)
					dy := math.Min(fv, 1-fv)
					cornerDist := math.Hypot(dx, dy)
					whiteRadius := math.Sqrt((1 - tone) / math.Pi)
					if cornerDist >= whiteRadius {
						inkSum++
					}
				}
			}
			c := r.Paper
			if count > 0 {
				c = blendPaper(c, Opaque(0.05, 0.05, 0.07), inkSum/float64(n*n))
			}
			img.SetNRGBA(px, py, c.ToNRGBA())
		}
	}
	return img
}
