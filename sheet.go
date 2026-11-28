package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
)

const (
	sheetWidth  = 1440
	sheetHeight = 1170
)

type renderedIcon struct {
	Def   iconDef
	Prof  opticalProfile
	Image *image.RGBA
	Crop  image.Rectangle
}

func renderAllIcons() map[int][]renderedIcon {
	out := make(map[int][]renderedIcon, len(opticalProfiles))
	for _, prof := range opticalProfiles {
		for _, def := range iconSet {
			img := renderIcon(def, prof)
			out[prof.Size] = append(out[prof.Size], renderedIcon{
				Def:   def,
				Prof:  prof,
				Image: img,
				Crop:  focusCrop(prof.Size, def.Focus, prof.FocusCrop),
			})
		}
	}
	return out
}

func renderMainSheet(icons map[int][]renderedIcon) *image.RGBA {
	img := newCanvas(sheetWidth, sheetHeight, palette.Paper)
	drawHeader(img)

	rowTop := 176
	rowHeight := 146
	for i, def := range iconSet {
		y := rowTop + i*rowHeight
		drawMainRow(img, y, def, icons)
		if i < len(iconSet)-1 {
			fillRect(img, 56, y+rowHeight-1, sheetWidth-112, 1, palette.Rule)
		}
	}
	drawFooter(img)
	return img
}

func drawHeader(img *image.RGBA) {
	fillRect(img, 56, 42, 36, 4, palette.Accent)
	drawText(img, 104, 39, 1, palette.Muted, "PURE GO / PIXEL FITTED / NO GRAPHICS SDK")
	drawText(img, 54, 64, 4, palette.Ink, "OPTICAL ICON SCALE")
	drawText(img, 56, 112, 2, palette.Muted, "ONE VECTOR SOURCE / THREE OPTICAL PROFILES")

	x := 968
	fillRect(img, x, 44, 416, 1, palette.Rule)
	drawText(img, x, 58, 1, palette.Muted, "OPTICAL STROKE RAMP")
	drawText(img, x, 78, 3, palette.Ink, "1 / 2 / 3 PX")
	drawText(img, x, 112, 1, palette.Muted, "16 PX")
	drawText(img, x+104, 112, 1, palette.Muted, "24 PX")
	drawText(img, x+208, 112, 1, palette.Muted, "48 PX")
	drawText(img, x+328, 112, 1, palette.Accent, "DETAIL GATES")
	fillRect(img, 56, 150, sheetWidth-112, 1, palette.Rule)
}

func drawMainRow(img *image.RGBA, y int, def iconDef, icons map[int][]renderedIcon) {
	drawText(img, 56, y+9, 2, palette.Accent, def.Number)
	drawText(img, 56, y+38, 3, palette.Ink, def.Name)
	drawText(img, 56, y+75, 1, palette.Muted, def.Note)
	drawText(img, 56, y+94, 1, palette.Muted, "FOCUS: LOCAL DETAIL")

	cellX := []int{270, 640, 1010}
	for i, prof := range opticalProfiles {
		row := icons[prof.Size][indexOfIcon(def.Name)]
		drawMainCell(img, cellX[i], y, row)
	}
}

func drawMainCell(img *image.RGBA, x, y int, row renderedIcon) {
	prof := row.Prof
	drawText(img, x, y+8, 2, palette.Ink, strconv.Itoa(prof.Size)+" PX")
	strokeLabel := strconv.Itoa(prof.Stroke) + " PX STROKE"
	drawText(img, x+144, y+12, 1, palette.Muted, strokeLabel)
	drawPanel(img, x, y+32, 86, 86)
	drawPanel(img, x+110, y+32, 96, 96)

	iconX := x + (86-prof.Size)/2
	iconY := y + 32 + (86-prof.Size)/2
	drawImageAt(img, row.Image, iconX, iconY)

	cropLen := 2
	if prof.FocusCrop >= 10 {
		cropLen = 3
	}
	drawFocusCorners(img,
		iconX+row.Crop.Min.X-1,
		iconY+row.Crop.Min.Y-1,
		row.Crop.Dx()+2,
		row.Crop.Dy()+2,
		cropLen,
		palette.Accent,
	)
	drawNearestCrop(img, row.Image, row.Crop, x+110, y+32, 96)

	drawText(img, x, y+127, 1, palette.Muted, "NATIVE 1X")
	zoom := 96 / prof.FocusCrop
	drawText(img, x+110, y+127, 1, palette.Accent, "DETAIL "+strconv.Itoa(zoom)+"X")
	drawText(img, x+218, y+127, 1, palette.Muted, prof.Detail)
}

func drawFooter(img *image.RGBA) {
	fillRect(img, 56, 1066, sheetWidth-112, 1, palette.Rule)
	drawText(img, 56, 1084, 1, palette.Accent, "IMPLEMENTATION RULES")
	columns := []struct {
		x     int
		title string
		body  string
	}{
		{56, "STROKE", "1 - 2 - 3 PX / OPTICAL WEIGHT"},
		{496, "SIMPLIFY", "DROP SECONDARY MARKS BELOW 24"},
		{936, "ALIGN", "ODD TO .5 / EVEN TO .0"},
	}
	for _, col := range columns {
		drawText(img, col.x, 1103, 1, palette.Muted, col.title)
		drawText(img, col.x, 1129, 2, palette.Ink, col.body)
	}
	drawText(img, 920, 1084, 1, palette.Muted, "RENDERED BY GO STANDARD LIBRARY")
}

func drawPanel(img *image.RGBA, x, y, w, h int) {
	fillRect(img, x, y, w, h, palette.Panel)
	fillRect(img, x, y, w, 1, palette.Rule)
	fillRect(img, x, y+h-1, w, 1, palette.Rule)
	fillRect(img, x, y, 1, h, palette.Rule)
	fillRect(img, x+w-1, y, 1, h, palette.Rule)
}

func indexOfIcon(name string) int {
	for i, def := range iconSet {
		if def.Name == name {
			return i
		}
	}
	return 0
}

func writePNG(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func renderOutputs(outDir string) error {
	icons := renderAllIcons()
	if err := writePNG(filepath.Join(outDir, "optical-icons.png"), renderMainSheet(icons)); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, "optical-zooms.png"), renderZoomSheet(icons)); err != nil {
		return err
	}
	for _, prof := range opticalProfiles {
		dir := filepath.Join(outDir, "native-"+strconv.Itoa(prof.Size))
		for _, row := range icons[prof.Size] {
			path := filepath.Join(dir, lowerASCII(row.Def.Name)+".png")
			if err := writePNG(path, row.Image); err != nil {
				return err
			}
		}
	}
	return nil
}

func lowerASCII(s string) string {
	out := []byte(s)
	for i, b := range out {
		if b >= 'A' && b <= 'Z' {
			out[i] = b + ('a' - 'A')
		}
	}
	return string(out)
}

func renderZoomSheet(icons map[int][]renderedIcon) *image.RGBA {
	const width = 1440
	const height = 1280
	img := newCanvas(width, height, palette.Paper)
	fillRect(img, 56, 42, 36, 4, palette.Accent)
	drawText(img, 104, 39, 1, palette.Muted, "PIXEL INSPECTION / NEAREST NEIGHBOR")
	drawText(img, 54, 64, 4, palette.Ink, "LOCAL FOCUS")
	drawText(img, 56, 112, 2, palette.Muted, "THE IDENTIFYING FEATURE OF EACH ICON / 8-20X")
	fillRect(img, 56, 150, width-112, 1, palette.Rule)

	rowTop := 176
	rowHeight := 166
	cellX := []int{270, 640, 1010}
	for i, def := range iconSet {
		y := rowTop + i*rowHeight
		drawText(img, 56, y+9, 2, palette.Accent, def.Number)
		drawText(img, 56, y+38, 3, palette.Ink, def.Name)
		drawText(img, 56, y+75, 1, palette.Muted, def.Note)

		for j, prof := range opticalProfiles {
			row := icons[prof.Size][i]
			x := cellX[j]
			drawText(img, x, y+8, 2, palette.Ink, strconv.Itoa(prof.Size)+" PX")
			cropLabel := strconv.Itoa(prof.FocusCrop) + " PX CROP"
			drawText(img, x+96, y+12, 1, palette.Muted, cropLabel)
			drawPanel(img, x, y+30, 120, 120)

			factor := 120 / prof.FocusCrop
			drawNearestCrop(img, row.Image, row.Crop, x, y+30, 120)
			drawPixelGrid(img, x, y+30, 120, factor)
			drawText(img, x, y+157, 1, palette.Accent, strconv.Itoa(factor)+"X DETAIL")

			sourceX := x + 138
			drawPanel(img, sourceX, y+30, 86, 86)
			iconX := sourceX + (86-prof.Size)/2
			iconY := y + 30 + (86-prof.Size)/2
			drawImageAt(img, row.Image, iconX, iconY)
			drawFocusCorners(img,
				iconX+row.Crop.Min.X-1,
				iconY+row.Crop.Min.Y-1,
				row.Crop.Dx()+2,
				row.Crop.Dy()+2,
				2,
				palette.Accent,
			)
			drawText(img, sourceX, y+123, 1, palette.Muted, "1X SOURCE")
			drawText(img, sourceX, y+137, 1, palette.Muted, prof.Detail)
		}
		if i < len(iconSet)-1 {
			fillRect(img, 56, y+rowHeight-1, width-112, 1, palette.Rule)
		}
	}

	fillRect(img, 56, 1194, width-112, 1, palette.Rule)
	drawText(img, 56, 1214, 1, palette.Accent, "FOCUS CHOICE")
	drawText(img, 56, 1237, 2, palette.Ink, "EACH CROP CENTERS ON AN IDENTITY FEATURE")
	drawText(img, 910, 1214, 1, palette.Muted, "PIXEL GRID = SOURCE SAMPLES")
	drawText(img, 910, 1237, 2, palette.Ink, "NO INTERPOLATION")
	return img
}

func drawPixelGrid(img *image.RGBA, x, y, size, step int) {
	if step < 4 {
		return
	}
	grid := palette.Ink
	for offset := step; offset < size; offset += step {
		blendRect(img, x+offset, y, 1, size, grid, 0.11)
		blendRect(img, x, y+offset, size, 1, grid, 0.11)
	}
}
