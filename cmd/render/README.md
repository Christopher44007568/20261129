# Adaptive Text Overlay Renderer

Pure-Go (standard library only) renderer that composites high-contrast text
over a busy generated image and verifies WCAG contrast for three ink scenarios:
white text, black text and colored (yellow) text.

## Run

```
go run ./cmd/render [output-dir]
```

Default output directory is `artifacts`. It writes `background.png`,
`white-text.png`, `black-text.png`, `color-text.png` and
`contrast-report.json`.

Tests:

```
go test ./...
```

## Pipeline

1. **Complex background** (`background.go`): checker board, vertical stripes,
   filled circles/rectangles and deterministic film grain create local
   luminance flips that attack thin strokes.
2. **Bitmap text** (`font.go`, `mask.go`): a built-in 5x7 font is rasterized
   with integer scaling; the outline is produced by circular dilation minus
   the fill, so glyph edges stay blocky and crisp.
3. **Adaptive backing plate** (`plate.go`): a rounded-rect SDF plate picks a
   dark ink backing for light text and a light backing for dark text. Bisection
   finds the smallest alpha whose worst-case text contrast clears
   `ContrastTarget`, capped at `plateMaxAlpha` (0.55) so the image still shows
   through and coverage stays around 15% of the canvas.
4. **Adaptive stroke** (`render.go`): black and white outline ink are both
   scored against every edge pixel on the plate-only backdrop; the ink with the
   better worst-case contrast is used for the whole caption. This is driven by
   the background but stays coherent, avoiding per-pixel speckle on checker and
   stripe detail.
5. **Contrast check** (`contrast.go`): WCAG relative luminance and contrast
   ratios are measured for fill and outline pixels against the pre-ink
   backdrop, plus the raw no-overlay baseline. Worst and median ratios, pass
   flags, plate alpha/coverage and geometry are emitted as JSON.

All thresholds, geometry and colors are deterministic; there are no external
dependencies beyond the Go standard library.
