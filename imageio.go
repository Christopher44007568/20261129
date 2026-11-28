package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func hashImage(img *image.RGBA) string {
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%d,%d,", img.Bounds().Dx(), img.Bounds().Dy())))
	h.Write(img.Pix)
	return hex.EncodeToString(h.Sum(nil))
}

func pixelDelta(a, b *image.RGBA) int {
	if a.Bounds() != b.Bounds() {
		return -1
	}
	delta := 0
	for i := 0; i < len(a.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] ||
			a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
			delta++
		}
	}
	return delta
}

// RenderMaterialImage produces a standalone material ball. No text or mode
// label is included so before/after prune images can be compared byte-for-byte.
func RenderMaterialImage(program *MaterialProgram, mode string, accent RGBA, size int) *image.RGBA {
	if size < 160 {
		size = 160
	}
	c := NewCanvas(size, size)
	c.Fill(hexRGBA("#0a1015"))
	for y := 0; y < size; y++ {
		alpha := uint8(4 + y*10/size)
		c.FillRect(0, float64(y), float64(size), 1, rgba(63, 105, 112, alpha))
	}
	drawSphere(c, float64(size)/2, float64(size)*0.46, float64(size)*0.33, program, mode, accent)
	return c.Image()
}

type ImageStats struct {
	NonBackground int
	Distinct      int
	Accent        int
}

func inspectImage(img *image.RGBA, accent RGBA) ImageStats {
	bg := hexRGBA("#0a1015")
	seen := make(map[uint32]bool)
	stats := ImageStats{}
	accR := float64(accent.R) - 0.2126*float64(accent.R) - 0.7152*float64(accent.G) - 0.0722*float64(accent.B)
	accG := float64(accent.G) - 0.2126*float64(accent.R) - 0.7152*float64(accent.G) - 0.0722*float64(accent.B)
	accB := float64(accent.B) - 0.2126*float64(accent.R) - 0.7152*float64(accent.G) - 0.0722*float64(accent.B)
	accLen := math.Hypot(math.Hypot(accR, accG), accB)
	for i := 0; i < len(img.Pix); i += 4 {
		r, g, b := img.Pix[i], img.Pix[i+1], img.Pix[i+2]
		if r == bg.R && g == bg.G && b == bg.B {
			continue
		}
		stats.NonBackground++
		key := uint32(r)<<16 | uint32(g)<<8 | uint32(b)
		if !seen[key] {
			seen[key] = true
			stats.Distinct++
		}
		luma := 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
		cr, cg, cb := float64(r)-luma, float64(g)-luma, float64(b)-luma
		chroma := math.Hypot(math.Hypot(cr, cg), cb)
		if accLen > 0 && chroma > 8 && (cr*accR+cg*accG+cb*accB)/accLen > 3 {
			stats.Accent++
		}
	}
	return stats
}
