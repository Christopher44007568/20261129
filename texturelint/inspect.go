package main

import (
	"fmt"
	"image"
	"strings"
)

// Severity levels for findings.
const (
	SevInfo = "INFO"
	SevWarn = "WARN"
	SevErr  = "ERROR"
)

// Finding is a single diagnostic produced by a check.
type Finding struct {
	Check    string `json:"check"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// TextureReport aggregates everything we learn about one texture.
type TextureReport struct {
	File        string    `json:"file"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	PowerOfTwo  bool      `json:"powerOfTwo"`
	MipLevels   int       `json:"mipLevels"`   // levels present in the source file
	MipExpected int       `json:"mipExpected"` // full chain length for these dimensions
	HasAlpha    bool      `json:"hasAlpha"`
	AlphaMin    int       `json:"alphaMin"` // -1 when opaque-only format
	AlphaMax    int       `json:"alphaMax"`
	ColorSpace  string    `json:"colorSpace"` // srgb | linear | unknown
	Findings    []Finding `json:"findings"`
	Fallback    string    `json:"fallback,omitempty"`
	MipChainDir string    `json:"mipChainDir,omitempty"`
	PreviewFile string    `json:"previewFile,omitempty"`
}

func isPow2(n int) bool {
	return n > 0 && n&(n-1) == 0
}

// fullMipChainLen returns the number of levels in a complete mip chain,
// following the floor(dim/2) rule down to 1x1 (works for NPOT too).
func fullMipChainLen(w, h int) int {
	levels := 1
	for w > 1 || h > 1 {
		if w > 1 {
			w /= 2
		}
		if h > 1 {
			h /= 2
		}
		levels++
	}
	return levels
}

// checkSize validates power-of-two dimensions and records the NPOT fallback.
func checkSize(r *TextureReport) {
	w, h := r.Width, r.Height
	r.PowerOfTwo = isPow2(w) && isPow2(h)
	r.MipExpected = fullMipChainLen(w, h)
	if r.PowerOfTwo {
		r.Findings = append(r.Findings, Finding{
			Check: "size", Severity: SevInfo,
			Message: fmt.Sprintf("%dx%d is power-of-two; full mip chain has %d levels", w, h, r.MipExpected),
		})
		return
	}
	r.Findings = append(r.Findings, Finding{
		Check: "size", Severity: SevErr,
		Message: fmt.Sprintf("%dx%d is not power-of-two; samplers requiring POT cannot mip-map this texture (distant shimmer)", w, h),
	})
	r.Fallback = fmt.Sprintf(
		"NPOT fallback: distant sampling falls back to the base level with bilinear filtering only (no mipmapping). "+
			"Re-export at a power-of-two size (e.g. %dx%d) or re-run with -pad to preview a padded chain.",
		nextPow2(w), nextPow2(h))
}

func nextPow2(n int) int {
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}

// checkMips reports on the mip chain present in the source. PNG/JPEG carry a
// single level, so anything expecting precomputed mips is missing them.
func checkMips(r *TextureReport, embeddedLevels int) {
	r.MipLevels = embeddedLevels
	missing := r.MipExpected - embeddedLevels
	if missing <= 0 {
		r.Findings = append(r.Findings, Finding{
			Check: "mips", Severity: SevInfo,
			Message: fmt.Sprintf("full mip chain present (%d levels)", embeddedLevels),
		})
		return
	}
	r.Findings = append(r.Findings, Finding{
		Check: "mips", Severity: SevWarn,
		Message: fmt.Sprintf("mip chain incomplete: %d of %d levels present (%d missing); "+
			"auto-generated chain keeps the base level pixel-identical", embeddedLevels, r.MipExpected, missing),
	})
}

// checkAlpha inspects the alpha channel for emptiness (fully opaque or fully
// transparent), both of which cause wasted memory or broken blending.
func checkAlpha(r *TextureReport, img image.Image) {
	b := img.Bounds()
	opaque, transparent := true, true
	minA, maxA := 0xffff, 0
	sawAlpha := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			ai := int(a >> 8)
			if ai < minA {
				minA = ai
			}
			if ai > maxA {
				maxA = ai
			}
			if ai != 255 {
				opaque = false
				sawAlpha = true
			}
			if ai != 0 {
				transparent = false
			}
		}
	}
	r.HasAlpha = sawAlpha || alphaChannelInFormat(img)
	r.AlphaMin, r.AlphaMax = minA, maxA
	switch {
	case transparent:
		r.Findings = append(r.Findings, Finding{
			Check: "alpha", Severity: SevErr,
			Message: "alpha channel is entirely 0: texture renders fully transparent",
		})
	case opaque && alphaChannelInFormat(img):
		r.Findings = append(r.Findings, Finding{
			Check: "alpha", Severity: SevWarn,
			Message: "alpha channel present but entirely uniformly 255 (empty): wasted memory, may force the transparent render path",
		})
	case opaque:
		r.Findings = append(r.Findings, Finding{
			Check: "alpha", Severity: SevInfo,
			Message: "no alpha channel; texture is fully opaque",
		})
	default:
		r.Findings = append(r.Findings, Finding{
			Check: "alpha", Severity: SevInfo,
			Message: fmt.Sprintf("alpha channel in use (min=%d max=%d)", minA, maxA),
		})
	}
}

func alphaChannelInFormat(img image.Image) bool {
	switch img.(type) {
	case *image.NRGBA, *image.NRGBA64, *image.RGBA, *image.RGBA64, *image.Alpha, *image.Alpha16:
		return true
	}
	return false
}

// checkColorSpace combines container metadata with filename heuristics.
func checkColorSpace(r *TextureReport, fileName string, meta colorSpaceHint) {
	hint := meta
	lower := strings.ToLower(fileName)
	normalLike := strings.Contains(lower, "_n.") || strings.Contains(lower, "_normal") ||
		strings.Contains(lower, "_nrm") || strings.Contains(lower, "_bump")
	switch {
	case normalLike && hint == spaceSRGB:
		r.ColorSpace = "srgb"
		r.Findings = append(r.Findings, Finding{
			Check: "colorspace", Severity: SevErr,
			Message: "normal/data map flagged sRGB: it must be sampled as linear or lighting will be wrong",
		})
	case normalLike:
		r.ColorSpace = "linear"
		r.Findings = append(r.Findings, Finding{
			Check: "colorspace", Severity: SevInfo,
			Message: "normal/data map treated as linear (correct)",
		})
	case hint == spaceUnknown:
		r.ColorSpace = "unknown"
		r.Findings = append(r.Findings, Finding{
			Check: "colorspace", Severity: SevWarn,
			Message: "no sRGB/gAMA/ICC metadata: sampler color space is ambiguous; albedo maps should be tagged sRGB",
		})
	default:
		r.ColorSpace = hint.String()
		r.Findings = append(r.Findings, Finding{
			Check: "colorspace", Severity: SevInfo,
			Message: "color space declared as " + hint.String(),
		})
	}
}
