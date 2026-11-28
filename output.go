package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

type renderTarget struct {
	w, h  int
	scale int
}

var renderTargets = []renderTarget{
	{w: 96, h: 54, scale: 8},
	{w: 128, h: 72, scale: 6},
	{w: 192, h: 108, scale: 4},
}

type renderResult struct {
	target    renderTarget
	frame     *pixelFrame
	native    string
	magnified string
	colors    int
}

func generateAssets(outputDir string) ([]renderResult, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, err
	}
	scene := renderScene()
	if err := writePNG(filepath.Join(outputDir, "source.png"), scene.image()); err != nil {
		return nil, err
	}

	results := make([]renderResult, 0, len(renderTargets))
	for _, target := range renderTargets {
		frame := pixelate(scene, target.w, target.h)
		nativeName := fmt.Sprintf("pixel_%dx%d.png", target.w, target.h)
		largeName := fmt.Sprintf("magnified_%dx%d.png", target.w, target.h)
		nativePath := filepath.Join(outputDir, nativeName)
		largePath := filepath.Join(outputDir, largeName)
		if err := writePNG(nativePath, frame.image()); err != nil {
			return nil, err
		}
		if err := writePNG(largePath, magnify(frame, target.scale)); err != nil {
			return nil, err
		}
		results = append(results, renderResult{
			target: target, frame: frame,
			native: nativeName, magnified: largeName,
			colors: paletteUse(frame),
		})
	}

	if err := writePNG(filepath.Join(outputDir, "contact_sheet.png"), makeContactSheet(results)); err != nil {
		return nil, err
	}
	if err := writeGallery(outputDir, results); err != nil {
		return nil, err
	}
	return results, nil
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	return encoder.Encode(file, img)
}

func paletteUse(frame *pixelFrame) int {
	var used [len(palette)]bool
	count := 0
	for _, index := range frame.index {
		if !used[index] {
			used[index] = true
			count++
		}
	}
	return count
}

func makeContactSheet(results []renderResult) *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, 2400, 624))
	fillImageRect(sheet, 0, 0, sheet.Rect.Dx(), sheet.Rect.Dy(), cInk)
	fillImageRect(sheet, 0, 0, sheet.Rect.Dx(), 3, cCoral)
	fillImageRect(sheet, 24, 72, sheet.Rect.Dx()-24, 74, cNavy)

	drawText(sheet, 24, 20, 3, "MULTISCALE PIXEL STUDY", cBone)
	drawText(sheet, 24, 50, 1, "SAME SCENE / THREE GRIDS / CONTOUR-LOCKED DOWNSAMPLING", cSage)
	drawText(sheet, 1962, 24, 1, "PALETTE 16", cAmber)
	drawText(sheet, 1962, 40, 1, "AREA + MIP + MASKS", cSage)

	for i, result := range results {
		x := 24 + i*792
		label := fmt.Sprintf("%d X %d / %dX", result.target.w, result.target.h, result.target.scale)
		drawText(sheet, x, 88, 2, label, cCream)
		drawText(sheet, x+560, 90, 1, fmt.Sprintf("%d COLORS", result.colors), cSage)
		draw.Draw(sheet, image.Rect(x, 116, x+768, 548), magnify(result.frame, result.target.scale), image.Point{}, draw.Src)
		fillImageRect(sheet, x, 552, x+768, 555, cNavy)
		drawText(sheet, x, 564, 1, "EDGE MASK / CHARACTER SILHOUETTE / PLATFORM LIP", cMint)
	}

	drawText(sheet, 24, 594, 1, "SOURCE 960 X 540  >  MIP CHAIN  >  SEMANTIC COVERAGE  >  16-COLOR QUANTIZER", cSage)
	for i, c := range palette {
		x := 1830 + i*33
		fillImageRect(sheet, x, 588, x+22, 610, c)
	}
	return sheet
}
