package main

import (
	"image/color"
	"math"
)

// ContrastThreshold is the minimum WCAG contrast used for the large display
// text rendered by this program (large text / non-body copy).
const ContrastThreshold = 3.0

// ContrastTarget adds a small engineering margin above the pass threshold so
// rounding in 8-bit compositing cannot push the reported worst case below it.
const ContrastTarget = ContrastThreshold + 0.15

// srgbToLinear converts an 8-bit sRGB channel to its linear-light value.
func srgbToLinear(v uint8) float64 {
	c := float64(v) / 255.0
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// RelativeLuminance implements the WCAG 2.x relative luminance definition.
func RelativeLuminance(r, g, b uint8) float64 {
	rl := srgbToLinear(r)
	gl := srgbToLinear(g)
	bl := srgbToLinear(b)
	return 0.2126*rl + 0.7152*gl + 0.0722*bl
}

// LuminanceRGB is a convenience wrapper around RelativeLuminance.
func LuminanceRGB(c color.RGBA) float64 {
	return RelativeLuminance(c.R, c.G, c.B)
}

// ContrastRatio returns the WCAG contrast ratio (>= 1) between two colors.
func ContrastRatio(a, b color.RGBA) float64 {
	la := LuminanceRGB(a)
	lb := LuminanceRGB(b)
	light, dark := la, lb
	if dark > light {
		light, dark = dark, light
	}
	return (light + 0.05) / (dark + 0.05)
}

// BetterContrastColor picks the candidate with the higher contrast against bg.
func BetterContrastColor(bg color.RGBA, candidates ...color.RGBA) color.RGBA {
	best := candidates[0]
	bestRatio := ContrastRatio(bg, best)
	for _, c := range candidates[1:] {
		if r := ContrastRatio(bg, c); r > bestRatio {
			best, bestRatio = c, r
		}
	}
	return best
}
