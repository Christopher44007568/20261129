package main

import (
	"image"
	"math"
)

// RenderPoolPanel draws the same tiled bottom and water column with either
// the accumulated caustic map or a flat ambient water illumination.
func RenderPoolPanel(light Light, caustics CausticMap, size int, enabled bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	const floorRadius = 1.04
	scale := 2 * floorRadius / float64(size)
	waterTint := RGB{0.72, 0.96, 0.90}.Mul(0.92)
	causticTint := RGB{0.62, 1.00, 0.92}
	invSpan := 1.0 / (2 * floorRadius)

	for py := 0; py < size; py++ {
		z := -floorRadius + (float64(py)+0.5)*scale
		for px := 0; px < size; px++ {
			x := -floorRadius + (float64(px)+0.5)*scale
			albedo := poolTileAlbedo(x, z)

			shade := 0.285
			extra := RGB{}
			if enabled {
				u := (x + floorRadius) * invSpan
				v := (z + floorRadius) * invSpan
				c := math.Max(0, caustics.Sample(u, v))
				focused := math.Pow(c, 1.22)
				shade = 0.075 + 0.40*focused
				extra = causticTint.Mul(0.030 * math.Pow(math.Max(0, c-1.20), 0.82))
			}

			// A very slow, purely analytic tone variation keeps the tiles from
			// looking like a repeating texture without introducing flicker.
			mottle := 0.95 + 0.05*math.Sin(2.1*x+1.3*z)*math.Sin(0.9*x-2.6*z+0.4)
			color := albedo.Mul(shade * mottle).Add(extra).MulRGB(waterTint)

			r2 := (x*x + z*z) / (floorRadius * floorRadius)
			color = color.Mul(1 - 0.28*math.Pow(r2, 1.35))
			color = toneMapRGB(color)
			off := img.PixOffset(px, py)
			rgba := colorFromLinear(color)
			img.Pix[off], img.Pix[off+1], img.Pix[off+2], img.Pix[off+3] = rgba.R, rgba.G, rgba.B, 255
		}
	}
	return img
}

func poolTileAlbedo(x, z float64) RGB {
	const tile = 0.345
	gx := (x + 8.3) / tile
	gz := (z + 5.7) / tile
	ix, iz := int(math.Floor(gx)), int(math.Floor(gz))
	fx := gx - float64(ix)
	fz := gz - float64(iz)

	edge := math.Min(math.Min(fx, 1-fx), math.Min(fz, 1-fz)) * tile
	grout := 1 - smoothstep(0.0015, 0.0070, edge)
	bevel := math.Exp(-math.Pow((edge-0.012)/0.007, 2)) * 0.08

	jitter := hash01(ix, iz)
	tileColor := RGB{
		R: 0.018 + 0.006*jitter,
		G: 0.090 + 0.020*jitter,
		B: 0.098 + 0.018*(1-jitter),
	}
	groutColor := RGB{0.0100, 0.0430, 0.0470}
	c := mixRGB(tileColor, groutColor, grout)
	c = c.Add(RGB{0.010, 0.045, 0.046}.Mul(bevel))

	// Pale mineral streaks in the plaster are fixed in world space.
	streak := math.Pow(math.Max(0, math.Sin(7.7*x+2.1*z+1.3)*math.Sin(3.1*x-5.3*z)), 8)
	return c.Add(RGB{0.006, 0.018, 0.018}.Mul(streak))
}
